package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	panelFooterStyle  = "panelFooterStyle"
	panelActionSettle = 80 * time.Millisecond
)

func (p *quickPanel) panelAction(c *ui.Context, key, label string, primary, disabled bool, action func()) ui.Element {
	return panelAction(c, key, label, primary, disabled, p.vault.text(panelFooterStyle) == "keycaps", action)
}

func panelAction(c *ui.Context, key, label string, primary, disabled, keycaps bool, action func()) ui.Element {
	t := c.Theme()
	button := ui.ButtonBase(c).Role(ui.RoleButton).Label(label).Height(22).Padding(0, 4).Gap(6).Radius(5).Disabled(disabled)
	color := t.TextMuted
	var fill float32
	if button.Hovered() {
		color = t.Text
		fill = .04
	}
	if primary {
		color = t.Accent
	}
	switch {
	case button.IsDisabled():
		button.Jump("fill", 0)
	case button.Pressed():
		fill = button.Jump("fill", .13)
	default:
		fill = button.AnimateTo("fill", fill, ui.Animation{Duration: panelActionSettle, NonMotion: true})
	}
	button.Background(t.Text.Alpha(fill))
	button.Children(func() {
		if key != "" {
			text := func() { ui.Text(c, key).TextColor(color).FontSize(11).SingleLine() }
			if keycaps {
				ui.Row(c).Height(18).MinWidth(20).Padding(0, 4).Center().Radius(4).
					Border(1, t.Border).Background(t.Text.Alpha(.05)).Children(text)
			} else {
				text()
			}
		}
		ui.Text(c, label).TextColor(color).FontSize(11).SingleLine()
	}).OnClick(action)
	return button
}

func (p *quickPanel) panelFooter(c *ui.Context, content func()) ui.Element {
	return ui.Row(c).FillWidth().Padding(7, 18, 9).Gap(12).AlignItems(ui.Center).Children(content)
}

func (p *quickPanel) statusText(c *ui.Context) ui.Element {
	text := smallText(c, p.status).FontSize(11).SingleLine().Tooltip(p.status)
	if p.failed {
		text.TextColor(c.Theme().Danger)
	}
	return text
}

func (p *quickPanel) permissionAction(c *ui.Context) {
	t := c.Theme()
	ui.Text(c, "Couldn’t paste.").FontSize(11).TextColor(t.Danger).Shrink(0)
	ui.Text(c, "Grant Accessibility in System Settings").FontSize(11).TextColor(t.TextMuted).Shrink(0)
	ui.Box(c).Grow(1)
	p.panelAction(c, "", "Open Settings", false, false, p.openPermissionGuide).Bind(&p.permissionButton)
}

func (p *quickPanel) footer(c *ui.Context) ui.Element {
	return p.panelFooter(c, func() {
		row, ok := p.selected()
		switch {
		case p.pasting:
			smallText(c, "Inserting…")
			ui.Box(c).Grow(1)
			p.panelAction(c, "↵", "Insert", true, true, nil)
		case p.needsAccessibility():
			p.permissionAction(c)
		case p.insertionErr != nil:
			p.statusText(c).MinWidth(0).Grow(1)
			if ok && p.deleteID == nil {
				p.panelAction(c, "⌥↵", "Copy", false, false, p.copySelected)
				p.panelAction(c, "↵", "Insert", true, false, p.insert)
			}
		case !ok:
			if p.query != "" {
				p.panelAction(c, "esc", "Clear search", false, false, p.escape)
			}
			if p.status != "" {
				p.statusText(c).MinWidth(0).Grow(1)
			} else {
				ui.Box(c).Grow(1)
			}
			p.panelAction(c, "⌘N", "New", false, false, p.newSnippet)
		default:
			p.panelAction(c, "⌘N", "New", false, false, p.newSnippet)
			p.panelAction(c, "⌘,", "Manage", false, false, p.manage)
			if p.status != "" {
				p.statusText(c).MinWidth(0).Grow(1)
			} else {
				ui.Box(c).Grow(1)
			}
			p.panelAction(c, "⌥↵", "Copy", false, p.deleteID != nil, p.copySelected)
			p.panelAction(c, "⌘↵", "Edit", false, row.IsSkill || p.deleteID != nil, p.editSelected)
			p.panelAction(c, "⌘⌫", "Delete", false, row.IsSkill || p.deleteID != nil, p.askDelete)
			p.panelAction(c, "↵", "Insert", true, p.deleteID != nil, p.insert)
		}
	}).Height(panelFooterHeight).Shrink(0)
}

func panelField(c *ui.Context, field ui.Element, label string) ui.Element {
	t := c.Theme()
	field.Label(label).FillWidth().Padding(9, 12).Radius(9).FontSize(13.5).
		Background(t.Surface).Border(1, ui.Transparent).FocusRing(true)
	if field.FocusWithin() {
		// Programmatic focus between fields does not always show MyGo's keyboard ring.
		field.Background(t.SurfaceHover).Border(1, t.Focus)
	}
	return field
}

func fieldLabel(c *ui.Context, label string) {
	t := c.Theme()
	ui.Text(c, strings.ToUpper(label)).FontSize(10.5).LetterSpacing(.8).TextColor(t.TextMuted)
}

func (p *quickPanel) fieldView(c *ui.Context) {
	insertion := p.insertion
	cancel := func() {
		p.insertion = nil
		p.feedback(nil, "")
		p.input.Focus()
	}
	submit := func() { p.paste(insertion) }
	advance := func(i int) {
		if i+1 >= len(insertion.focus) {
			submit()
		} else {
			insertion.focus[i+1].Focus()
		}
	}
	c.OnWindowShortcut(0, ui.KeyEscape, cancel)
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, submit)
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Gap(5).Padding(20, 26, 14).Children(func() {
			ui.Text(c, insertion.phrase.Phrase).FontSize(19).Bold().SingleLine().FillWidth()
			count := fmt.Sprintf("%d fields", len(insertion.fields))
			if len(insertion.fields) == 1 {
				count = "1 field"
			}
			smallText(c, count+" · this snippet asks for input")
		})
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).Gap(12).Padding(0, 26, 12).FillWidth().Children(func() {
				for i := range insertion.fields {
					f := &insertion.fields[i]
					label := f.label
					if label == "" {
						label = fmt.Sprintf("Field %d", i+1)
					}
					ui.Column(c).Key(i).Gap(4).FillWidth().Children(func() {
						ui.Row(c).AlignItems(ui.Baseline).Gap(8).Children(func() {
							fieldLabel(c, label)
							if f.kind == "textarea" && insertion.focus[i].Focused(c) {
								smallText(c, "⇧↵ New line").FontSize(11).SingleLine()
							}
						})
						var field ui.Element
						switch f.kind {
						case "select":
							field = ui.Select(c, &f.value, f.choices).
								OnShortcut(0, ui.KeyEnter, func() { advance(i) })
						default:
							if f.kind == "textarea" {
								field = ui.TextAreaBase(c, &f.value).Height(62).LineHeight(1.6)
							} else {
								field = ui.TextInputBase(c, &f.value)
							}
							field.OnTextKey(func(k ui.TextKey) bool {
								if k.Key != ui.KeyEnter || (k.Mods != 0 && k.Mods != ui.Cmd) {
									return false
								}
								f.value = k.Text()
								if k.Mods == ui.Cmd {
									submit()
								} else {
									advance(i)
								}
								return true
							})
						}
						panelField(c, field, label).Bind(&insertion.focus[i])
					})
				}
			})
		})
		p.panelFooter(c, func() {
			p.panelAction(c, "esc", "Back", false, false, cancel)
			current := slices.IndexFunc(insertion.focus, func(h ui.Handle) bool { return h.Focused(c) })
			if current >= 0 {
				insertion.currentField = current
			}
			last := len(insertion.fields) - 1
			if p.needsAccessibility() {
				p.permissionAction(c)
			} else {
				if p.insertionErr != nil {
					p.statusText(c).MinWidth(0).Grow(1)
				} else {
					ui.Box(c).Grow(1)
				}
				if insertion.currentField < last {
					p.panelAction(c, "↵", "Next field", false, false, func() { advance(insertion.currentField) })
				}
			}
			insertKey := "⌘↵"
			if current == last {
				insertKey = "↵"
			}
			p.panelAction(c, insertKey, "Insert", true, false, submit)
		})
	})
}

type panelEdit struct {
	original    Phrase
	draft       Phrase
	discard     bool
	fields      [4]ui.Handle
	lastField   int
	keepEditing ui.Handle
	titleError  string
	err         error
}

func (p *quickPanel) newSnippet() {
	p.startEdit(Phrase{Type: "plain", Status: "iterating"})
}

func (p *quickPanel) startEdit(row Phrase) {
	if row.IsSkill || p.pasting || p.deleteID != nil {
		return
	}
	p.edit = &panelEdit{original: row, draft: row}
}

func (p *quickPanel) backFromEdit() {
	edit := p.edit
	if edit.discard {
		edit.discard = false
		edit.fields[edit.lastField].Focus()
	} else if edit.draft != edit.original {
		edit.discard = true
		edit.keepEditing.Focus()
	} else {
		p.closeEdit()
	}
}

func (p *quickPanel) closeEdit() {
	p.edit = nil
	p.input.Focus()
}

func (p *quickPanel) saveEdit() {
	edit := p.edit
	if edit.discard {
		return
	}
	edit.err, edit.titleError = nil, ""
	if strings.TrimSpace(edit.draft.Phrase) == "" {
		edit.titleError = "Enter a title."
		edit.fields[0].Focus()
		return
	}
	draft := edit.draft
	if draft.ID != nil {
		current, err := p.vault.store.Find("id", draft.ID)
		if err != nil {
			edit.err = err
			return
		}
		current.Phrase, current.ExpandedText, current.Type, current.Status = draft.Phrase, draft.ExpandedText, draft.Type, draft.Status
		draft = current
	}
	id, err := p.vault.store.Save(draft)
	if errors.Is(err, errDuplicatePhrase) {
		edit.titleError = "A snippet already has this title. Use a different title."
		edit.fields[0].Focus()
		return
	}
	if err != nil {
		edit.err = err
		return
	}
	selected, _ := p.selected()
	p.feedback(nil, "")
	p.reload(selected.ID, p.chosen)
	p.closeEdit()
	if p.onChange != nil {
		p.onChange(id)
	}
}

func (p *quickPanel) editView(c *ui.Context) {
	edit := p.edit
	draft := &edit.draft
	c.OnWindowShortcut(0, ui.KeyEscape, p.backFromEdit)
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, p.saveEdit)
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(16, 26).Gap(14).AlignItems(ui.Center).Children(func() {
			panelAction(c, "‹", "Back", false, edit.discard, false, p.backFromEdit)
			title := "New snippet"
			if draft.ID != nil {
				title = "Edit snippet"
			}
			ui.Text(c, title).FontSize(19).Bold()
		})
		ui.Column(c).Padding(0, 26, 10).Gap(5).Grow(1).FillWidth().Children(func() {
			fieldLabel(c, "Title")
			panelField(c, ui.TextInputBase(c, &draft.Phrase), "Title").AutoFocus().Disabled(edit.discard).
				Bind(&edit.fields[0]).OnChange(func() { edit.titleError = "" })
			if edit.titleError != "" {
				smallText(c, edit.titleError).TextColor(c.Theme().Danger)
			}
			ui.Box(c).Height(5)
			fieldLabel(c, "Content")
			panelField(c, ui.TextAreaBase(c, &draft.ExpandedText), "Content").Grow(1).Disabled(edit.discard).Bind(&edit.fields[1])
			ui.Box(c).Height(5)
			ui.Row(c).Gap(14).Children(func() {
				types := []string{"plain", "markdown", "html"}
				ui.Column(c).Grow(1).Gap(5).Children(func() {
					format := phraseFormatLabel(draft.Type)
					if draft.Type == "mdwysiwyg" {
						format = "Markdown"
					}
					fieldLabel(c, "Format")
					panelField(c, ui.Select(c, &format, []string{"Plain text", "Markdown", "HTML"}), "Format").
						Disabled(edit.discard).Bind(&edit.fields[2]).OnChange(func() {
						for _, kind := range types {
							if format == phraseFormatLabel(kind) {
								draft.Type = kind
								break
							}
						}
					})
				})
				ui.Column(c).Grow(1).Gap(5).Children(func() {
					ids := []string{"stable", "iterating", "archived"}
					labels := []string{"Stable", "Iterating", "Archived"}
					status := labels[max(0, slices.Index(ids, draft.Status))]
					fieldLabel(c, "Status")
					panelField(c, ui.Select(c, &status, labels), "Status").Disabled(edit.discard).Bind(&edit.fields[3]).OnChange(func() {
						draft.Status = ids[slices.Index(labels, status)]
					})
				})
			})
		})
		p.panelFooter(c, func() {
			if edit.discard {
				smallText(c, "Discard unsaved changes?").Grow(1)
				keepEditing := p.panelAction(c, "esc", "Keep editing", false, false, p.backFromEdit).
					Bind(&edit.keepEditing).Padding(0, 5).Radius(4).Border(1, ui.Transparent)
				if keepEditing.Focused() {
					keepEditing.Border(1, c.Theme().Focus)
				}
				p.panelAction(c, "", "Discard", true, false, p.closeEdit)
				return
			}
			if i := slices.IndexFunc(edit.fields[:], func(h ui.Handle) bool { return h.Focused(c) }); i >= 0 {
				edit.lastField = i
			}
			if edit.err != nil {
				smallText(c, edit.err.Error()).TextColor(c.Theme().Danger).SingleLine().Grow(1)
			} else {
				ui.Box(c).Grow(1)
			}
			p.panelAction(c, "⌘↵", "Save", true, false, p.saveEdit)
		})
	})
}
