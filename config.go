package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

const panelCaretWidth = "panelCaretWidth"
const panelPasteDelayMS = "panelPasteDelayMS"

func loadConfig(profile string) (map[string]any, error) {
	config := map[string]any{
		"theme": "system", "language": "en", "autostart": true,
		"dbPath":        filepath.Join(profile, "caret.sqlite"),
		"showOnStartup": true, "firstRun": true, "initializeTables": true,
		"recentFiles": []string{}, "skillDir": "",
		"enabledSkills": []string{}, panelFooterStyle: "text", "homeSortOrder": nil,
	}
	if err := os.MkdirAll(profile, 0755); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(profile, "config.json"))
	if os.IsNotExist(err) {
		return config, nil
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &config)
	return config, err
}

func (v *Vault) saveConfig() error {
	data, err := json.MarshalIndent(v.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(v.profile, "config.json"), data, 0644)
}

func (v *Vault) text(key string) string {
	value, _ := v.config[key].(string)
	return value
}

func (v *Vault) searchCaretWidth() float64 {
	if width, ok := v.config[panelCaretWidth].(float64); ok {
		return width
	}
	return 1
}

func (v *Vault) pasteDelayMS() float64 {
	if delay, ok := v.config[panelPasteDelayMS].(float64); ok {
		return min(100, max(0, math.Round(delay)))
	}
	return 0
}

func (v *Vault) switchDatabase(path string) error {
	v.config["dbPath"] = path
	v.config["showOnStartup"] = true
	recent := []string{path}
	for _, entry := range configStrings(v.config["recentFiles"]) {
		if entry != path && len(recent) < 10 {
			recent = append(recent, entry)
		}
	}
	v.config["recentFiles"] = recent
	if err := v.saveConfig(); err != nil {
		return err
	}
	// Match the existing restart behavior: an editor's pending changes must
	// never be applied to a different database with overlapping phrase IDs.
	mygo.App.Relaunch()
	return nil
}
