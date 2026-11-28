package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCaretProfileIsIndependent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CARET_PROFILE", "")
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(base, "other-snippet-app")
	if err := os.MkdirAll(unrelated, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unrelated, "config.json"), []byte(`{"theme":"dark","dbPath":"old.sqlite"}`), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTHER_SNIPPET_APP_PROFILE", unrelated)
	profile, err := profileDirectory()
	if err != nil {
		t.Fatal(err)
	}
	want := "caret"
	if previewBuild {
		want = "caret-native-preview"
	}
	if profile != filepath.Join(base, want) {
		t.Fatalf("Caret uses the old profile: %s", profile)
	}
	v, err := newVault(profile)
	if err != nil {
		t.Fatal(err)
	}
	defer v.store.db.Close()
	settings := v.config
	if settings["dbPath"] != filepath.Join(profile, "caret.sqlite") || settings["theme"] != "system" {
		t.Fatalf("Caret inherited old settings: %#v", settings)
	}
	if _, exists := settings["purchased"]; exists {
		t.Fatal("Caret still has the old purchase state")
	}
	if _, exists := settings["licenseAgreed"]; exists {
		t.Fatal("Caret still requires the old product's license onboarding")
	}
	override := t.TempDir()
	t.Setenv("CARET_PROFILE", override)
	if got, err := profileDirectory(); err != nil || got != override {
		t.Fatalf("Caret profile override: %q, %v", got, err)
	}
}
