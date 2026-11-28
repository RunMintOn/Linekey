package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

func (m *phraseManager) editView(c *ui.Context) {
	t := c.Theme()
	p := m.current
	if p == nil {
		managerSheet(c).Margin(0, 0, 0, 8).Center().Gap(10).Children(func() {
			smallText(c, "No phrase selected").FontSize(12.5)
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				managerKey(c, "⌘N")
				managerAction(c, "New phrase", t.TextMuted, m.newPhrase)
				smallText(c, "·  or pick one from the list").FontSize(11.5)
			})
		})
		return
	}
	ui.Row(c).Grow(1).MinWidth(0).Margin(0, 0, 0, 8).Gap(12).AlignItems(ui.Stretch).Children(func() {
		managerSheet(c).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(13, 16, 9).Children(func() {
				name := ui.TextInputBase(c, &p.Phrase).Placeholder("Phrase name").Label("Phrase name").
					FontSize(20).FontWeight(600).Grow(1).MinWidth(0).Padding(2, 1).Radius(5)
				if p.ID == nil {
					name.AutoFocus()
				}
				status := m.notice
				if status == "" && m.dirty {
					status = "Unsaved changes"
				} else if status == "" && p.ID != nil {
					status = "Saved"
				}
				smallText(c, status).FontSize(10.5).SingleLine()
				if p.ID == nil {
					managerAction(c, "Discard", t.TextMuted, func() {
						m.current, m.dirty, m.error = nil, false, ""
					})
				}
				if m.current != nil && m.dirty && m.error != "" && m.saveAt.IsZero() && strings.TrimSpace(p.Phrase) != "" {
					managerAction(c, "Retry", t.Danger, func() { m.flush() })
				}
			})
			if m.current == nil {
				return
			}
			ui.Row(c).Gap(8).Padding(0, 16, 11).AlignItems(ui.Center).Children(func() {
				hasChinese := strings.TrimSpace(p.Translation) != "" || m.editChinese
				if hasChinese {
					if managerReadingMode(c, &m.reading).Changed() {
						m.preview = false
						m.rememberReading()
					}
				} else {
					m.reading = 0
					ui.Text(c, "Original").FontWeight(600).FontSize(11).Padding(5, 10).Radius(6).
						Background(managerWell(t))
				}
				if m.reading == 0 && (p.Type == "markdown" || p.Type == "mdwysiwyg") {
					label := "Preview"
					if m.preview {
						label = "Source"
					}
					managerAction(c, label, t.TextMuted, func() { m.preview = !m.preview })
				}
				ui.Box(c).Grow(1)
				switch {
				case !hasChinese:
					managerAction(c, "Add Chinese", t.TextMuted, func() {
						m.reading, m.editChinese = max(1, m.preferredReading()), true
						m.rememberReading()
					})
				case m.reading != 0 && m.editChinese:
					managerAction(c, "Done", t.TextMuted, func() { m.editChinese = false })
				case m.reading != 0:
					managerAction(c, "Edit Chinese", t.TextMuted, func() { m.editChinese = true })
				}
			})
			if m.reading != 0 && strings.TrimSpace(p.Translation) != "" && p.TranslationSource != p.ExpandedText {
				ui.Row(c).AlignItems(ui.Center).Gap(4).Background(t.Accent.Alpha(.10)).
					Radius(6).Margin(0, 16, 13).Padding(1, 4, 1, 9).Children(func() {
					ui.Text(c, "Source changed · the Chinese translation may be out of date").
						FontSize(10.5).TextColor(t.Danger).Grow(1)
					if !m.editChinese {
						managerAction(c, "Update", t.Danger, func() { m.editChinese = true })
					}
				})
			}
			switch m.reading {
			case 1:
				ui.SplitPercent(c, &m.split, func() { m.original(c) }, func() { m.chinese(c) }).Grow(1).FillWidth()
			case 2:
				m.chinese(c)
			default:
				m.original(c)
			}
			ui.Divider(c)
			ui.Row(c).Padding(8, 17).Gap(9).Children(func() {
				format := phraseFormatLabel(p.Type)
				lines := m.source.Buffer.LineCount()
				if m.reading == 2 {
					format = "Chinese · Markdown"
					lines = m.translation.Buffer.LineCount()
				}
				smallText(c, format).FontSize(10.5)
				smallText(c, "·").FontSize(10.5)
				unit := "lines"
				if lines == 1 {
					unit = "line"
				}
				smallText(c, fmt.Sprintf("%d %s", lines, unit)).FontSize(10.5).Grow(1)
				if m.reading != 2 && !m.preview && m.rich == nil {
					pos := m.source.CursorPos()
					smallText(c, fmt.Sprintf("Ln %d, Col %d", pos.Line+1, pos.Col+1)).FontSize(10.5)
				}
			})
		})
		if m.current != nil {
			m.properties(c, p)
		}
	})
}

func managerReadingMode(c *ui.Context, mode *int) ui.Element {
	t := c.Theme()
	labels := [...]string{"Original", "Parallel", "Chinese"}
	parts := ui.SegmentedBase(c, mode, len(labels))
	return parts.Track.Label("Reading mode").Padding(2).Gap(2).Radius(7).
		Background(managerWell(t)).Children(func() {
		for i, label := range labels {
			segment, color := parts.Segment(i).Label(label).Padding(3, 9).Radius(5), t.TextMuted
			if i == *mode {
				surface := t.Surface
				if t.Dark {
					surface = ui.Hex("#2a2731")
				}
				segment.Background(surface)
				color = t.Text
			}
			segment.Children(func() { ui.Text(c, label).FontSize(11).TextColor(color).SingleLine() })
		}
	})
}

var readingModes = [...]string{"original", "parallel", "chinese"}

func (m *phraseManager) preferredReading() int {
	for i, mode := range readingModes {
		if m.vault.text("managerReadingMode") == mode {
			return i
		}
	}
	return 0
}

func (m *phraseManager) rememberReading() {
	m.updatePreference("managerReadingMode", readingModes[m.reading])
}

func (m *phraseManager) original(c *ui.Context) {
	ui.Column(c).Grow(1).MinWidth(0).FillWidth().Children(func() {
		if m.reading == 1 || m.current.Type == "mdwysiwyg" {
			ui.Row(c).Padding(5, 18, 8).Gap(5).AlignItems(ui.Center).Children(func() {
				if m.reading == 1 {
					managerSection(c, "ORIGINAL").Grow(1)
				} else {
					ui.Box(c).Grow(1)
				}
				if m.current.Type == "mdwysiwyg" {
					if m.rich == nil {
						nativeButton(c, "Rich editor", func() {
							m.rich = richtext.NewDocument(richtext.ParseMarkdown(m.source.Buffer.String()))
							m.richVersion, m.preview = m.rich.Version(), false
						})
					} else {
						d := m.rich
						nativeButton(c, "B", d.ToggleBold)
						nativeButton(c, "I", d.ToggleItalic)
						nativeButton(c, "Quote", d.ToggleQuote)
						nativeButton(c, "Source", func() { m.updateRichSource(); m.rich = nil })
					}
				}
			})
		}
		if m.preview {
			nativeReading(c, m.source.Buffer.String())
		} else if m.rich != nil {
			richtext.Editor(c, m.rich, richtext.EditorOptions{Label: "Content"}).FillWidth().Grow(1)
		} else {
			managerCode(c, &m.source, "Original content").Margin(3, 0, 0)
		}
	})
}

func (m *phraseManager) chinese(c *ui.Context) {
	ui.Column(c).Grow(1).MinWidth(0).FillWidth().Children(func() {
		managerSection(c, "CHINESE").Padding(5, 18, 8)
		if m.editChinese {
			managerCode(c, &m.translation, "Chinese translation").AutoFocus()
		} else {
			nativeReading(c, m.translation.Buffer.String())
		}
	})
}

func (m *phraseManager) updateRichSource() {
	if m.rich != nil && m.richVersion != m.rich.Version() {
		m.source.Buffer.Set(m.rich.Text().Markdown())
		m.richVersion = m.rich.Version()
	}
}

var phraseFormats = []string{"plain", "markdown", "mdwysiwyg", "html"}
var phraseFormatLabels = []string{"Plain text", "Markdown", "Markdown editor", "HTML"}
var phraseStatuses = []string{"stable", "iterating", "archived"}
var phraseStatusLabels = []string{"Stable", "Iterating", "Archived"}

func statusLabel(status string) string {
	for i, key := range phraseStatuses {
		if key == status {
			return phraseStatusLabels[i]
		}
	}
	return status
}

func phraseFormatLabel(format string) string {
	for i, key := range phraseFormats {
		if key == format {
			return phraseFormatLabels[i]
		}
	}
	return format
}

func (m *phraseManager) properties(c *ui.Context, p *Phrase) {
	t := c.Theme()
	width, _ := c.Size()
	propertyWidth := float32(198)
	if width <= compactManagerWidth {
		propertyWidth = 184
	}
	ui.Scroll(c).Width(propertyWidth).Shrink(0).Children(func() {
		ui.Column(c).Padding(17, 2, 4, 0).Gap(10).FillWidth().Children(func() {
			ui.Text(c, "Properties").FontWeight(600).FontSize(12.5).Padding(0, 4, 2)
			categories := []string{"Uncategorized"}
			ids := []*int64{nil}
			category := categories[0]
			for _, cat := range m.data.Categories {
				label := cat.Name
				if label == "Uncategorized" {
					label = "Uncategorized (category)"
				}
				categories, ids = append(categories, label), append(ids, &cat.ID)
				if p.CategoryID != nil && *p.CategoryID == cat.ID {
					category = label
				}
			}
			if managerSelect(c, "Category", "Category", &category, categories, managerWell(t)).FillWidth().Changed() {
				for i, label := range categories {
					if category == label {
						p.CategoryID = ids[i]
						break
					}
				}
			}
			status := statusLabel(p.Status)
			if managerSelect(c, "Status", "Status", &status, phraseStatusLabels, managerWell(t)).FillWidth().Changed() {
				for i, label := range phraseStatusLabels {
					if status == label {
						p.Status = phraseStatuses[i]
						break
					}
				}
			}
			format := phraseFormatLabel(p.Type)
			if managerSelect(c, "Format", "Format", &format, phraseFormatLabels, managerWell(t)).FillWidth().Changed() {
				for i, label := range phraseFormatLabels {
					if format == label {
						m.updateRichSource()
						p.Type = phraseFormats[i]
						m.preview, m.rich = false, nil
						m.setSourceLanguage()
						break
					}
				}
			}
			ui.Column(c).Gap(6).Padding(4, 0, 0).Children(func() {
				managerSection(c, "THOUGHTS").Padding(0, 4)
				ui.TextArea(c, &p.Note).Placeholder("Ideas to try next…").Label("Thoughts").Height(66).
					MinHeight(0).FillWidth().Background(managerWell(t)).Border(0, ui.Transparent).
					Padding(7, 9).FontSize(11.5).LineHeight(1.35)
			})
			if p.ID != nil {
				ui.Column(c).Gap(2).Children(func() {
					managerPropertyValue(c, "Uses", fmt.Sprint(p.UsageCount))
					managerPropertyValue(c, "Created", displayDate(p.DateAdd))
					if p.DateModified != nil {
						managerPropertyValue(c, "Edited", editedDate(c.Now(), *p.DateModified))
					}
				})
				ui.Column(c).AlignItems(ui.Start).Gap(2).Children(func() {
					managerAction(c, "Copy ID · "+p.ShortID, t.TextMuted, func() {
						if m.result(writeClipboard(p.ShortID, "")) {
							m.notice = "Phrase ID copied"
						}
					})
					managerAction(c, "Duplicate", t.TextMuted, m.duplicatePhrase)
					managerAction(c, "Delete phrase", t.Danger, func() { m.confirm = "phrase" })
				})
			}
		})
	})
}

func managerPropertyValue(c *ui.Context, label, value string) {
	ui.Row(c).Padding(0, 4).Children(func() {
		smallText(c, label).FontSize(11).Grow(1)
		ui.Text(c, value).FontSize(11).FontFeatures("tnum").SingleLine()
	})
}

func displayDate(date string) string {
	if len(date) >= 10 {
		return date[:10]
	}
	return date
}

func editedDate(now time.Time, date string) string {
	if edited, err := time.Parse(time.DateTime, date); err == nil {
		switch age := now.Sub(edited); {
		case age >= 0 && age < time.Minute:
			return "Just now"
		case age >= time.Minute && age < time.Hour:
			return fmt.Sprintf("%dm ago", age/time.Minute)
		case age >= time.Hour && age < 24*time.Hour:
			return fmt.Sprintf("%dh ago", age/time.Hour)
		}
	}
	return displayDate(date)
}
