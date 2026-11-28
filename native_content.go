package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo/ui/richtext"
)

//go:embed locales/native.json
var translationData []byte

var translations = func() map[string]map[string]string {
	var messages map[string]map[string]string
	if err := json.Unmarshal(translationData, &messages); err != nil {
		panic(err)
	}
	return messages
}()

func translated(locale, key string) string {
	if value := translations[locale][key]; value != "" {
		return value
	}
	if value := translations["en"][key]; value != "" {
		return value
	}
	return key
}

func (v *Vault) seedExamples() error {
	tx, err := v.store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, key := range []string{"email", "phone", "addr", "sig", "ty", "today"} {
		name := translated(v.text("language"), key)
		body := strings.ReplaceAll(translated(v.text("language"), fmt.Sprintf("examplePhrase%d", i+1)), "PHONE_ID", "ph0n31d")
		id := shortID()
		if key == "phone" {
			id = "ph0n31d"
		}
		if _, err := tx.Exec(`INSERT INTO phrases(phrase,expanded_text,type,short_id,dateModified) VALUES (?,?,'plain',?,CURRENT_TIMESTAMP)`, name, body, id); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	v.store.fresh = false
	v.config["firstRun"], v.config["initializeTables"] = false, false
	return v.saveConfig()
}

func clipboardHTML(kind, content string) string {
	switch kind {
	case "html":
		return content
	case "markdown", "mdwysiwyg":
		return richtext.ParseMarkdown(content).HTML()
	default:
		return ""
	}
}

func (v *Vault) sendSnippet(p Phrase, content string, paste bool) error {
	writer := writeClipboard
	if paste {
		writer = func(text, html string) error { return pasteContent(v, text, html) }
	}
	if err := writer(content, clipboardHTML(p.Type, content)); err != nil {
		return err
	}
	if p.ID != nil && !p.IsSkill {
		if err := v.store.Increment(p.ID); err != nil {
			if !paste {
				return err
			}
			log.Printf("recording snippet usage: %v", err)
		}
	}
	return nil
}

func (v *Vault) insertionSource(p Phrase) (string, error) {
	if p.IsSkill {
		content, err := v.skillContent(p.SkillName)
		return content["content"], err
	}
	var lookupErr error
	content := resolveReferences(p.ExpandedText, func(id string) (string, bool) {
		ref, err := v.store.Find("short_id", id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			lookupErr = err
		}
		return ref.ExpandedText, err == nil
	}, p.ShortID)
	return content, lookupErr
}
