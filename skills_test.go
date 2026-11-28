package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSkillsDiscoverySearchAndRawContent(t *testing.T) {
	v := testVault(t)
	root := t.TempDir()
	dir := filepath.Join(root, "different-folder")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: reviewer\ndescription: >-\n  Review code\n  with care\n---\n\n{{date}} stays literal.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	v.config["skillDir"], v.config["enabledSkills"] = root, []string{"reviewer"}
	list, err := v.listSkills(true)
	if err != nil {
		t.Fatal(err)
	}
	skill := list[0]
	if skill.Description != "Review code with care" || !skill.Mismatch || !skill.Enabled {
		t.Fatalf("metadata: %#v", skill)
	}
	rows, err := v.search("/review")
	if err != nil || len(rows) != 1 || rows[0].ID != "skill:reviewer" {
		t.Fatalf("slash search: %#v, %v", rows, err)
	}
	raw, err := v.insertionSource(rows[0])
	if err != nil || raw != content {
		t.Fatalf("raw insertion content: %q, %v", raw, err)
	}
	rows, _ = v.search("review")
	if len(rows) != 0 {
		t.Fatal("Skills leaked into non-slash search")
	}
	preview, err := v.skillContent("reviewer")
	if err != nil || preview["content"] != content {
		t.Fatalf("preview: %#v, %v", preview, err)
	}
	catalogue, _ := v.store.List()
	if len(catalogue.Phrases) != 0 {
		t.Fatal("external Skill stored as a phrase")
	}
}
