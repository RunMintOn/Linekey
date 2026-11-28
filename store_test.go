package main

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestV4MigrationAndEditHistory(t *testing.T) {
	profile := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(profile, "caret.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE categories (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
		CREATE TABLE phrases (
			id INTEGER PRIMARY KEY, phrase TEXT, expanded_text TEXT, type TEXT, short_id TEXT UNIQUE,
			usageCount INTEGER, dateAdd DATETIME, dateLastUsed DATETIME,
			category_id INTEGER, status TEXT, note TEXT);
		CREATE TABLE schema_version (version INTEGER PRIMARY KEY);
		INSERT INTO schema_version VALUES (3);
		INSERT INTO phrases VALUES (1,'Existing','Keep me','plain','abc1234',133,'2020-01-01 00:00:00',
			'2020-02-01 00:00:00',NULL,'stable','Original note');`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	v, err := newVault(profile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { v.store.db.Close() }()
	phrase := func() map[string]any {
		t.Helper()
		result, err := v.store.Find("id", 1)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		return fields
	}
	p := phrase()
	if modified, exists := p["dateModified"]; !exists || modified != nil || p["dateAdd"] != "2020-01-01 00:00:00" ||
		p["usageCount"] != float64(133) || p["short_id"] != "abc1234" || p["status"] != "stable" {
		t.Fatalf("migration lost history: %#v", p)
	}
	if err := v.store.Increment(1); err != nil {
		t.Fatal(err)
	}
	if p = phrase(); p["dateModified"] != nil || p["usageCount"] != float64(134) {
		t.Fatalf("usage became an edit: %#v", p)
	}
	edited, err := v.store.Find("id", 1)
	if err != nil {
		t.Fatal(err)
	}
	edited.Note = "Managed edit"
	if _, err := v.store.Save(edited); err != nil {
		t.Fatal(err)
	}
	if p = phrase(); p["dateModified"] == nil || p["note"] != "Managed edit" {
		t.Fatalf("manager edit missing: %#v", p)
	}
	v.store.db.Close()
	v, err = newVault(profile)
	if err != nil {
		t.Fatal(err)
	}
	if reopened := phrase(); reopened["dateModified"] != p["dateModified"] || reopened["usageCount"] != float64(134) {
		t.Fatalf("V4 reopen changed history: %#v", reopened)
	}
}

func testVault(t *testing.T) *Vault {
	t.Helper()
	v, err := newVault(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.store.db.Close() })
	return v
}

func TestManualTranslationPersistence(t *testing.T) {
	v := testVault(t)
	id, err := v.store.Save(Phrase{Phrase: "Reading", ExpandedText: "Original article", Type: "plain", Status: "stable"})
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the pre-translation schema to exercise the existing-database upgrade.
	_, err = v.store.db.Exec(`ALTER TABLE phrases DROP COLUMN translation;
		ALTER TABLE phrases DROP COLUMN translation_source;
		UPDATE schema_version SET version=4;`)
	if err != nil {
		t.Fatal(err)
	}
	reopen := func() {
		t.Helper()
		v.store.db.Close()
		v.store, err = openStore(v.text("dbPath"))
		if err != nil {
			t.Fatal(err)
		}
	}
	reopen()
	p, err := v.store.Find("id", id)
	if err != nil || p.ExpandedText != "Original article" || p.Translation != "" || p.TranslationSource != "" {
		t.Fatalf("translation migration: %#v, %v", p, err)
	}
	p.Translation, p.TranslationSource = "# 中文文章\n\n保存一次，下次直接阅读。", p.ExpandedText
	if _, err := v.store.Save(p); err != nil {
		t.Fatal(err)
	}
	reopen()
	saved, err := v.store.Find("id", id)
	if err != nil || saved.Translation != p.Translation || saved.TranslationSource != "Original article" || saved.ExpandedText != "Original article" {
		t.Fatalf("translation did not survive reopening: %#v, %v", saved, err)
	}
	saved.ExpandedText = "Revised article"
	_, err = v.store.Save(saved)
	if err != nil {
		t.Fatal(err)
	}
	edited, err := v.store.Find("id", id)
	if err != nil || edited.ExpandedText != "Revised article" || edited.Translation != p.Translation || edited.TranslationSource != "Original article" {
		t.Fatalf("source edit lost the translation or its source: %#v, %v", edited, err)
	}
}

func TestManageSearchArchiveAndUsage(t *testing.T) {
	v := testVault(t)
	categoryID, err := v.store.AddCategory("Work")
	if err != nil {
		t.Fatal(err)
	}
	input := Phrase{Phrase: "邮件模板", ExpandedText: "Hello {{input:Name}}", Type: "markdown", Status: "stable", CategoryID: &categoryID, Note: "Original note"}
	id, err := v.store.Save(input)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := v.store.Increment(id); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := v.search("邮件")
	rows = rankPhrases(rows, "邮件", "usage", "en")
	if err != nil || len(rows) != 1 || rows[0].UsageCount != 2 {
		t.Fatalf("search: %#v, %v", rows, err)
	}
	input.ID, input.Status = id, "archived"
	if _, err := v.store.Save(input); err != nil {
		t.Fatal(err)
	}
	rows, err = v.search("")
	if err != nil || len(rows) != 0 {
		t.Fatalf("archived phrase visible: %#v, %v", rows, err)
	}
	if err := v.store.DeleteCategory(categoryID); err != nil {
		t.Fatal(err)
	}
	catalogue, err := v.store.List()
	if err != nil {
		t.Fatal(err)
	}
	p := catalogue.Phrases[0]
	if p.CategoryID != nil || p.Note != "Original note" || p.Status != "archived" || p.UsageCount != 2 {
		t.Fatalf("category deletion lost phrase properties: %#v", p)
	}
	input.CategoryID, input.Status = nil, "stable"
	if _, err := v.store.Save(input); err != nil {
		t.Fatal(err)
	}
	rows, _ = v.search("")
	if len(rows) != 1 {
		t.Fatal("restored phrase missing from search")
	}
	other, err := v.store.Save(Phrase{Phrase: "Unrelated", ExpandedText: "Keep this", Type: "plain", Status: "iterating"})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.store.Delete(id); err != nil {
		t.Fatal(err)
	}
	catalogue, err = v.store.List()
	if err != nil {
		t.Fatal(err)
	}
	remaining := catalogue.Phrases
	if len(remaining) != 1 || remaining[0].ID != other || remaining[0].ExpandedText != "Keep this" {
		t.Fatalf("deletion affected unrelated phrase: %#v", remaining)
	}
}

func TestExistingSchemaAndConfiguration(t *testing.T) {
	profile := t.TempDir()
	path := filepath.Join(profile, "existing.sqlite")
	store, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.Save(Phrase{Phrase: "Existing", ExpandedText: "Keep me", Type: "plain", Status: "stable"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec("UPDATE phrases SET short_id='abc1234',usageCount=133 WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	store.db.Close()
	config, err := loadConfig(profile)
	if err != nil {
		t.Fatal(err)
	}
	config["dbPath"], config["unknownPreference"], config["theme"] = path, "preserved", "dark"
	v := &Vault{profile: profile, config: config}
	if err := v.saveConfig(); err != nil {
		t.Fatal(err)
	}
	reopened, err := newVault(profile)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.store.db.Close()
	p, err := reopened.store.Find("short_id", "abc1234")
	if err != nil || p.UsageCount != 133 || p.ExpandedText != "Keep me" {
		t.Fatalf("existing data changed: %#v, %v", p, err)
	}
	if reopened.config["unknownPreference"] != "preserved" || reopened.text("theme") != "dark" {
		t.Fatal("existing configuration changed")
	}
}

func TestPhraseReferencesAndDuplicateNames(t *testing.T) {
	v := testVault(t)
	p := Phrase{Phrase: "Template", ExpandedText: "Original", Type: "plain", Status: "stable"}
	id, err := v.store.Save(p)
	if err != nil {
		t.Fatal(err)
	}
	saved, _ := v.store.Find("id", id)
	p.ID, p.ExpandedText = id, "{{phrase:"+saved.ShortID+"}}"
	if _, err := v.store.Save(p); err == nil {
		t.Fatal("self-reference accepted")
	}
	p.ExpandedText = `\{{phrase:` + saved.ShortID + "}}"
	if _, err := v.store.Save(p); err != nil {
		t.Fatalf("escaped reference rejected: %v", err)
	}
	for _, name := range []string{"Copy of Template", "Copy of Template (2)"} {
		duplicate, err := v.store.Duplicate(id, "Copy of")
		if err != nil || duplicate.Phrase != name || duplicate.ShortID == saved.ShortID || duplicate.UsageCount != 0 {
			t.Fatalf("duplicate: %#v, %v", duplicate, err)
		}
	}
}
