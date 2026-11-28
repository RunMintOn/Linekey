package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (m *phraseManager) settingsView(c *ui.Context) {
	t := c.Theme()
	back := func() {
		if m.document != "" {
			m.document = ""
		} else {
			m.settings = false
		}
	}
	c.OnWindowShortcut(0, ui.KeyEscape, back)
	gap := float32(19)
	if m.document != "" {
		gap = 11
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).FillWidth().MaxWidth(744).Gap(gap).Padding(20, 22).Children(func() {
			title := "Settings"
			if m.document == "help.md" {
				title = "Documentation"
			} else if m.document == "credits.md" {
				title = "Credits"
			}
			if m.document != "" {
				ui.Row(c).Children(func() { managerAction(c, "‹ Settings", t.TextMuted, back) })
			}
			ui.Text(c, title).FontWeight(600).FontSize(20)
			if m.document != "" {
				data, err := documents.ReadFile("templates/markdown/" + m.document)
				if m.result(err) {
					managerMarkdown(c, string(data))
				}
				return
			}
			m.quickPanelSettings(c)
			m.appearanceSettings(c)
			m.startupSettings(c)
			m.shortcutSettings(c)
			m.dataSettings(c)
			ui.Column(c).FillWidth().Children(func() {
				settingsHeading(c, "About")
				preferenceRow(c, appName+" "+appVersion, func() {
					managerAction(c, "Documentation", t.Text, func() { m.document = "help.md" })
					managerAction(c, "Credits", t.Text, func() { m.document = "credits.md" })
				})
			})
		})
	}).Key(m.document)
}

func settingsHeading(c *ui.Context, title string) {
	ui.Text(c, title).FontWeight(600).FontSize(12.5).Padding(2, 0, 8)
}

func preferenceRow(c *ui.Context, label string, view func()) {
	ui.Row(c).MinHeight(32).Padding(2, 0).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(12.5).Grow(1)
		view()
	})
}

func managerKey(c *ui.Context, text string) {
	t := c.Theme()
	smallText(c, text).FontSize(10).Height(18).MinWidth(18).Padding(2, 4).
		TextAlign(ui.Center).Radius(4).Background(managerWell(t)).Border(1, t.Border).SingleLine()
}

func settingsSelect(c *ui.Context, label string, value *string, options []string) bool {
	return managerSelect(c, label, "", value, options, managerWell(c.Theme())).Changed()
}

func (m *phraseManager) updatePreference(key string, value any) bool {
	old := m.vault.config[key]
	m.vault.config[key] = value
	if !m.result(m.vault.saveConfig()) {
		m.vault.config[key] = old
		return false
	}
	return true
}

func (m *phraseManager) quickPanelSettings(c *ui.Context) {
	ui.Column(c).FillWidth().Children(func() {
		settingsHeading(c, "Quick panel")
		preferenceRow(c, "Default sorting", func() {
			sort := "Most used"
			if m.vault.text("homeSortOrder") == "name" {
				sort = "Name A–Z"
			}
			if settingsSelect(c, "Default sorting", &sort, []string{"Most used", "Name A–Z"}) {
				order := "usage"
				if sort == "Name A–Z" {
					order = "name"
				}
				m.updatePreference("homeSortOrder", order)
			}
		})
		preferenceRow(c, "Footer style", func() {
			style := "Text"
			if m.vault.text(panelFooterStyle) == "keycaps" {
				style = "Keycaps"
			}
			if settingsSelect(c, "Quick panel footer style", &style, []string{"Text", "Keycaps"}) {
				m.updatePreference(panelFooterStyle, strings.ToLower(style))
				if m.vault.desktop != nil && m.vault.desktop.panel != nil {
					m.vault.desktop.panel.Invalidate()
				}
			}
		})
		preferenceRow(c, "Search caret width", func() {
			width := m.vault.searchCaretWidth()
			if ui.Slider(c, &width, 1, 4).Step(.5).Width(160).Label("Quick panel search caret width").FocusRing(true).Changed() {
				m.updatePreference(panelCaretWidth, width)
			}
			smallText(c, fmt.Sprintf("%g px", width)).Width(38).TextAlign(ui.End)
		})
		preferenceRow(c, "Delay before paste", func() {
			delay := m.vault.pasteDelayMS()
			if ui.NumberInput(c, &delay, 0, 100, 1).Width(145).Label("Delay before paste (ms)").
				Tooltip("Optional wait after closing the quick panel. Leave at 0 ms unless an app needs extra time.").Changed() {
				m.updatePreference(panelPasteDelayMS, delay)
			}
			smallText(c, "ms").Width(38).TextAlign(ui.End)
		})
	})
}

func (m *phraseManager) startupSettings(c *ui.Context) {
	ui.Column(c).FillWidth().Children(func() {
		settingsHeading(c, "Startup")
		preferenceRow(c, "Start at Login", func() {
			on := m.vault.config["autostart"] == true
			switcher := ui.Switch(c, &on).Label("Start at Login").Size(30, 17).Radius(9).
				Disabled(automated || previewBuild || os.Getenv("CARET_PROFILE") != "")
			if switcher.Changed() {
				if m.result(mygo.App.SetOpenAtLogin(on)) {
					m.updatePreference("autostart", on)
				}
			}
		})
	})
}

func (m *phraseManager) shortcutSettings(c *ui.Context) {
	ui.Column(c).FillWidth().Children(func() {
		settingsHeading(c, "Shortcuts")
		for _, row := range [...]struct{ label, key string }{
			{"Open quick panel", "⌘."},
			{"Open manager from quick panel", "⌘,"},
			{"New phrase", "⌘N"},
			{"Duplicate selected phrase", "⌘D"},
			{"Delete selected phrase", "⌘⌫"},
			{"Search phrases", "⌘F"},
		} {
			preferenceRow(c, row.label, func() {
				ui.Row(c).Gap(4).Children(func() {
					for _, key := range row.key {
						managerKey(c, string(key))
					}
				})
			})
		}
		smallText(c, "When editing text, shortcuts apply to the active field.").FontSize(11).Padding(4, 0, 0)
	})
}

func (m *phraseManager) appearanceSettings(c *ui.Context) {
	ui.Column(c).FillWidth().Children(func() {
		settingsHeading(c, "Appearance")
		preferenceRow(c, "Theme", func() {
			options := []string{"System", "Light", "Dark"}
			selected := "System"
			for _, option := range options {
				if strings.EqualFold(option, m.vault.text("theme")) {
					selected = option
					break
				}
			}
			if settingsSelect(c, "Theme", &selected, options) {
				value := strings.ToLower(selected)
				if m.updatePreference("theme", value) {
					mygo.Theme.SetSource(mygo.ThemeSource(value))
				}
			}
		})
		preferenceRow(c, "Language", func() {
			codes := []string{"en", "es", "pt", "fr", "de", "it"}
			labels := []string{"English", "Español", "Português", "Français", "Deutsch", "Italiano"}
			current := labels[0]
			for i, code := range codes {
				if code == m.vault.text("language") {
					current = labels[i]
				}
			}
			if settingsSelect(c, "Language", &current, labels) {
				for i, label := range labels {
					if label == current {
						m.updatePreference("language", codes[i])
						break
					}
				}
			}
		})
	})
}

func (m *phraseManager) dataSettings(c *ui.Context) {
	ui.Column(c).FillWidth().Children(func() {
		t := c.Theme()
		settingsHeading(c, "Data")
		path := m.vault.text("dbPath")
		preferenceRow(c, filepath.Base(path), func() {
			managerAction(c, "Show in Finder", t.TextMuted, func() { mygo.Shell.ShowItemInFolder(path) })
		})
		smallText(c, path).Font("Menlo").FontSize(11.5).SingleLine().Tooltip(path)
		preferenceRow(c, "Switch database", func() {
			managerAction(c, "Open Database…", t.Text, func() { m.chooseDatabase(false) }).Height(26).Background(managerWell(t))
		})
		preferenceRow(c, "Create database", func() {
			managerAction(c, "New Database…", t.Text, func() { m.chooseDatabase(true) }).Height(26).Background(managerWell(t))
		})
		showRecent := false
		for _, recent := range configStrings(m.vault.config["recentFiles"]) {
			if recent != path {
				if !showRecent {
					managerSection(c, "RECENT DATABASES").Padding(7, 0, 4)
					showRecent = true
				}
				if ui.Button(c, filepath.Base(recent)).Tooltip(recent).Clicked() && m.flush() {
					m.result(m.vault.switchDatabase(recent))
				}
			}
		}
	})
}

func (m *phraseManager) chooseDatabase(create bool) {
	if !m.flush() {
		return
	}
	filters := []mygo.FileFilter{{Name: "SQLite Database", Extensions: []string{"sqlite"}}}
	go func() {
		var path string
		var err error
		if create {
			path, err = mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: m.window, Title: "Create New Database", DefaultPath: "caret", Filters: filters})
			if path != "" && !strings.HasSuffix(strings.ToLower(path), ".sqlite") {
				path += ".sqlite"
			}
		} else {
			var paths []string
			paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: m.window, Title: "Open Database", Filters: filters})
			if len(paths) > 0 {
				path = paths[0]
			}
		}
		m.window.Update(func() {
			if m.result(err) && path != "" && m.flush() {
				m.result(m.vault.switchDatabase(path))
			}
		})
	}()
}
