package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
)

type phraseManager struct {
	vault         *Vault
	window        *mygo.Window
	data          Catalogue
	group         string
	filter        string
	search        ui.Ref
	sort          string
	list          ui.ListState
	chosen        int
	current       *Phrase
	source        editor.State
	translation   editor.State
	rich          *richtext.Document
	richVersion   uint64
	split         float32
	lastEdit      Phrase
	saveAt        time.Time
	dirty         bool
	reading       int
	editChinese   bool
	preview       bool
	error         string
	notice        string
	settings      bool
	document      string
	categoryMode  string
	categoryInput string
	confirm       string
	skill         string
	skillEntries  []Skill
	skillText     string
	skillPath     string
	skillEditor   editor.State
	enabledOnly   bool
}

const compactManagerWidth = 1160

func (m *phraseManager) result(err error) bool {
	m.error = ""
	if err != nil {
		m.error = err.Error()
	}
	return err == nil
}

func (m *phraseManager) reload() {
	data, err := m.vault.store.List()
	if m.result(err) {
		m.data = data
	}
}

func (m *phraseManager) snippetChanged(id any) {
	m.reload()
	if m.error != "" || m.current == nil || m.current.ID != id || m.dirty || *m.current != m.lastEdit {
		return
	}
	for _, row := range m.data.Phrases {
		if row.ID == id {
			m.load(row)
			return
		}
	}
	m.current, m.chosen = nil, -1
}

func (m *phraseManager) open(id any, mode string) {
	m.reload()
	if mode == "settings" {
		m.settings = true
		return
	}
	m.settings, m.document = false, ""
	if mode == "new" {
		m.newPhrase()
		return
	}
	if id != nil && m.flush() {
		m.group, m.filter = "all", ""
		for _, p := range m.data.Phrases {
			if p.ID == id {
				m.load(p)
				if mode == "delete" {
					m.confirm = "phrase"
				}
				return
			}
		}
	}
}

func (m *phraseManager) load(p Phrase) {
	m.current = &p
	m.source = editor.State{Buffer: editor.NewBuffer(p.ExpandedText), SoftWrap: true, NoScrollPastEnd: true}
	m.translation = editor.State{Buffer: editor.NewBuffer(p.Translation), SoftWrap: true, NoScrollPastEnd: true}
	m.translation.Buffer.SetLanguage(editor.LanguageForText("translation.md", ""))
	m.setSourceLanguage()
	m.lastEdit = p
	m.dirty, m.editChinese, m.preview = false, false, false
	m.rich, m.split = nil, 50
	m.reading, m.notice, m.error = 0, "", ""
	if strings.TrimSpace(p.Translation) != "" {
		m.reading = m.preferredReading()
	}
	m.saveAt = time.Time{}
}

func (m *phraseManager) setSourceLanguage() {
	ext := ".md"
	if m.current.Type == "html" {
		ext = ".html"
	}
	m.source.Buffer.SetLanguage(editor.LanguageForText("snippet"+ext, ""))
}

func (m *phraseManager) newPhrase() {
	if !m.flush() {
		return
	}
	p := Phrase{Type: "plain", Status: "iterating", CategoryID: m.categoryID()}
	if contains([]string{"stable", "iterating", "archived"}, m.group) {
		p.Status = m.group
	}
	m.load(p)
}

func (m *phraseManager) duplicatePhrase() {
	if m.current == nil || m.current.ID == nil || !m.flush() {
		return
	}
	p, err := m.vault.store.Duplicate(m.current.ID, "Copy of")
	if m.result(err) {
		m.group, m.filter = "all", ""
		m.load(p)
		m.reload()
	}
}

func (m *phraseManager) collect() {
	p := m.current
	if p == nil {
		return
	}
	m.updateRichSource()
	p.ExpandedText = m.source.Buffer.String()
	if text := m.translation.Buffer.String(); p.Translation != text {
		p.Translation = text
		p.TranslationSource = p.ExpandedText
		if strings.TrimSpace(text) == "" {
			p.TranslationSource = ""
		}
	}
}

func (m *phraseManager) flush() bool {
	if m.current == nil {
		return true
	}
	m.collect()
	if *m.current == m.lastEdit && !m.dirty {
		return true
	}
	if m.current.ID == nil && strings.TrimSpace(m.current.Phrase) == "" {
		if m.current.ExpandedText == "" && m.current.Translation == "" && m.current.Note == "" {
			return true
		}
		m.error = "Enter a name to save this snippet."
		return false
	}
	return m.save()
}

func (m *phraseManager) save() bool {
	m.saveAt = time.Time{}
	if m.current != nil {
		m.collect()
		id, err := m.vault.store.Save(*m.current)
		if !m.result(err) {
			m.dirty = true
			return false
		}
		p, err := m.vault.store.Find("id", id)
		if !m.result(err) {
			return false
		}
		*m.current, m.lastEdit = p, p
		m.dirty = false
		m.reload()
	}
	return true
}

func (m *phraseManager) categoryID() *int64 {
	id, err := strconv.ParseInt(strings.TrimPrefix(m.group, "category:"), 10, 64)
	if err != nil {
		return nil
	}
	return &id
}

func (m *phraseManager) setGroup(group string) {
	if group == m.group || !m.flush() {
		return
	}
	m.group, m.filter = group, ""
	m.current, m.chosen = nil, -1
	m.categoryMode, m.notice, m.error = "", "", ""
	if group == "skills" {
		m.refreshSkills(false)
	}
}

func (m *phraseManager) groupName() string {
	switch m.group {
	case "stable":
		return "Stable"
	case "iterating":
		return "Iterating"
	case "archived":
		return "Archived"
	case "skills":
		return "External Skills"
	case "usage":
		return "Usage"
	}
	if id := m.categoryID(); id != nil {
		for _, cat := range m.data.Categories {
			if cat.ID == *id {
				return cat.Name
			}
		}
	}
	return "All phrases"
}

func (m *phraseManager) rows() []Phrase {
	cat := m.categoryID()
	needle := searchKey(strings.TrimSpace(m.filter))
	rows := make([]Phrase, 0, len(m.data.Phrases))
	for _, p := range m.data.Phrases {
		if cat != nil {
			if p.CategoryID == nil || *cat != *p.CategoryID {
				continue
			}
		} else if m.group != "all" && p.Status != m.group {
			continue
		}
		if needle == "" || strings.Contains(searchKey(p.Phrase), needle) || strings.Contains(searchKey(p.ExpandedText), needle) {
			rows = append(rows, p)
		}
	}
	slices.SortStableFunc(rows, func(a, b Phrase) int {
		var order int
		switch m.sort {
		case "Recently edited":
			aDate, bDate := a.DateAdd, b.DateAdd
			if a.DateModified != nil {
				aDate = *a.DateModified
			}
			if b.DateModified != nil {
				bDate = *b.DateModified
			}
			order = cmp.Compare(bDate, aDate)
		case "Recently created":
			order = cmp.Compare(b.DateAdd, a.DateAdd)
		case "Most used":
			order = cmp.Compare(b.UsageCount, a.UsageCount)
		}
		if order == 0 {
			order = cmp.Compare(searchKey(a.Phrase), searchKey(b.Phrase))
		}
		return order
	})
	return rows
}

func (m *phraseManager) view(c *ui.Context) {
	t := managerTheme(c)
	if m.group == "" {
		m.group = "all"
	}
	if m.sort == "" {
		m.sort = "Recently edited"
	}
	c.OnShortcut(ui.Cmd, ui.KeyComma, func() {
		m.settings = !m.settings
		m.document = ""
	})
	c.OnShortcut(ui.Cmd, ui.KeyS, func() {
		if m.current != nil {
			m.flush()
		}
	})
	if !m.settings && m.group != "skills" && m.group != "usage" {
		c.OnShortcut(ui.Cmd, ui.KeyN, m.newPhrase)
		if !c.FocusTakesText() {
			c.OnShortcut(ui.Cmd, ui.KeyF, func() { m.search.Focus(c) })
			c.OnShortcut(ui.Cmd, ui.KeyD, m.duplicatePhrase)
			c.OnShortcut(ui.Cmd, ui.KeyBackspace, func() {
				if m.current != nil && m.current.ID != nil {
					m.confirm = "phrase"
				}
			})
		}
	}
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(8, 10, 8, 0).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
			m.sidebar(c)
			switch {
			case m.settings:
				managerSheet(c).Margin(0, 0, 0, 8).Children(func() { m.settingsView(c) })
			case m.group == "usage":
				managerSheet(c).Margin(0, 0, 0, 8).Children(func() { m.usageView(c) })
			case m.group == "skills":
				managerSheet(c).Margin(0, 0, 0, 8).Children(func() { m.skillsView(c) })
			default:
				m.phraseList(c)
				m.editView(c)
			}
		})
		if m.error != "" {
			ui.Text(c, m.error).TextColor(t.Danger).Padding(7, 14)
		}
	})
	m.showConfirmation(c)
	if m.current != nil {
		m.collect()
		if *m.current != m.lastEdit {
			m.lastEdit, m.dirty = *m.current, true
			m.saveAt = c.Now().Add(650 * time.Millisecond)
		}
		if !m.saveAt.IsZero() {
			switch remaining := m.saveAt.Sub(c.Now()); {
			case remaining > 0:
				c.After(remaining)
			case strings.TrimSpace(m.current.Phrase) != "":
				m.save()
				c.Invalidate()
			default:
				m.saveAt = time.Time{}
			}
		}
	}
}

func (m *phraseManager) sidebar(c *ui.Context) {
	restore := managerNavigationTheme(c)
	defer restore()
	t := c.Theme()
	statusCounts, categoryCounts := map[string]int{}, map[int64]int{}
	for _, p := range m.data.Phrases {
		statusCounts[p.Status]++
		if p.CategoryID != nil {
			categoryCounts[*p.CategoryID]++
		}
	}
	item := func(id, name string, count int) {
		el := ui.SidebarItem(c, id, nil, name).Label(name).Height(26).Gap(7).Padding(0, 8).
			FontSize(12.5)
		if id == "stable" || id == "iterating" || id == "archived" {
			el.Padding(0, 8, 0, 22).Draw(func(p *ui.Painter, r ui.Rect) {
				x, y := r.X+11.5, r.Y+r.H/2
				var circle ui.Path
				circle.Circle(x, y, 3)
				switch id {
				case "stable":
					p.FillPath(&circle, t.TextMuted)
				case "iterating":
					p.StrokePath(&circle, 1, t.TextMuted)
					var half ui.Path
					half.MoveTo(x, y-3).QuadTo(x-6, y, x, y+3).Close()
					p.FillPath(&half, t.TextMuted)
				case "archived":
					p.StrokePath(&circle, 1, t.TextMuted.Alpha(.55))
				}
			})
		}
		if !m.settings && id == m.group {
			el.FontWeight(600)
		}
		el.Children(func() {
			if count >= 0 {
				managerMetric(c, count).FontSize(10)
			}
		})
	}
	ui.Column(c).Width(176).Shrink(0).Padding(0, 9).Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				group := m.group
				if m.settings {
					group = ""
				}
				if ui.Sidebar(c, &group, func() {
					item("all", "All phrases", len(m.data.Phrases))
					managerSection(c, "STATUS").Padding(14, 8, 4)
					item("stable", "Stable", statusCounts["stable"])
					item("iterating", "Iterating", statusCounts["iterating"])
					item("archived", "Archived", statusCounts["archived"])
					ui.Row(c).Padding(8, 2, 3, 8).AlignItems(ui.Center).Children(func() {
						managerSection(c, "CATEGORIES").Grow(1)
						managerAction(c, "+", t.TextMuted, func() {
							m.settings, m.document = false, ""
							m.categoryMode, m.categoryInput = "add", ""
						})
					})
					for _, cat := range m.data.Categories {
						item(fmt.Sprintf("category:%d", cat.ID), cat.Name, categoryCounts[cat.ID])
					}
					managerSection(c, "TOOLS").Padding(12, 8, 4)
					skillCount := -1
					if m.group == "skills" {
						skillCount = len(m.skillEntries)
					}
					item("skills", "External Skills", skillCount)
					item("usage", "Usage", -1)
				}).Gap(1).Padding(0).FillWidth().Changed() {
					m.settings, m.document = false, ""
					m.setGroup(group)
				}
				if m.settings {
					return
				}
				if m.categoryMode != "" {
					ui.Column(c).Gap(5).Padding(6).Children(func() {
						input := ui.TextInput(c, &m.categoryInput).Label("Category name").Placeholder("Category name").FillWidth().AutoFocus()
						if input.Submitted() {
							m.saveCategory()
						}
						ui.Row(c).Gap(3).Children(func() {
							nativeButton(c, "Save", m.saveCategory)
							nativeButton(c, "Cancel", func() { m.categoryMode = "" })
						})
					})
				} else if m.categoryID() != nil {
					ui.Row(c).Gap(4).Padding(6).Children(func() {
						nativeButton(c, "Rename", func() { m.categoryMode, m.categoryInput = "rename", m.groupName() })
						nativeButton(c, "Delete", func() { m.confirm = "category" })
					})
				}
			})
		})
		ui.Row(c).Padding(4, 0, 0).Children(func() {
			section := ""
			if m.settings {
				section = "settings"
			}
			if ui.Sidebar(c, &section, func() {
				ui.SidebarItem(c, "settings", nil, "Settings").Label("Settings").Height(26).Padding(0, 8).
					FontSize(12.5).Children(func() {
					managerKey(c, "⌘,")
				})
			}).Padding(0).FillWidth().Changed() {
				m.settings, m.document = true, ""
			}
		})
	})
}

func (m *phraseManager) saveCategory() {
	name := strings.TrimSpace(m.categoryInput)
	if name == "" {
		m.error = "Enter a category name."
		return
	}
	id := m.categoryID()
	var err error
	if id != nil && m.categoryMode == "rename" {
		_, err = m.vault.store.db.Exec("UPDATE categories SET name=? WHERE id=?", name, *id)
	} else {
		_, err = m.vault.store.AddCategory(name)
	}
	if m.result(err) {
		m.categoryMode = ""
		m.reload()
	}
}

func (m *phraseManager) phraseList(c *ui.Context) {
	t := c.Theme()
	width, _ := c.Size()
	listWidth := float32(252)
	if width <= compactManagerWidth {
		listWidth = 244
	}
	rows := m.rows()
	ui.Column(c).Width(listWidth).Shrink(0).Padding(0, 8).Children(func() {
		ui.Column(c).Padding(0, 4, 3).Gap(7).Children(func() {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Text(c, m.groupName()).FontWeight(600).SingleLine().Grow(1)
				managerAction(c, "+ New", t.Danger, m.newPhrase)
			})
			placeholder := "Search phrases"
			if m.group == "all" && m.filter == "" && len(rows) > 0 {
				placeholder = "Search " + phraseCount(len(rows))
			}
			managerSearch(c, &m.filter, placeholder, "Search phrases").Ref(&m.search)
			managerSelect(c, "Sort phrases", "", &m.sort, []string{"Recently edited", "Recently created", "Most used", "Name A–Z"}, ui.Transparent).
				Padding(0, 2).Height(18).AlignSelf(ui.Start).TextColor(t.TextMuted)
		})
		m.chosen = -1
		if m.current != nil {
			m.chosen = slices.IndexFunc(rows, func(p Phrase) bool { return p.ID == m.current.ID })
		}
		m.list.Selected = &m.chosen
		m.list.Key = func(i int) any { return rows[i].ID }
		m.list.Label = func(i int) string { return rows[i].Phrase }
		if len(rows) == 0 {
			message := "No phrases"
			if strings.TrimSpace(m.filter) != "" {
				message = "No matching phrases"
			}
			smallText(c, message).Padding(10)
		}
		categories := make(map[int64]string, len(m.data.Categories))
		for _, cat := range m.data.Categories {
			categories[cat.ID] = cat.Name
		}
		restore := managerNavigationTheme(c)
		list := ui.List(c, &m.list, len(rows), func(i int) {
			p := rows[i]
			ui.Column(c).Padding(6, 9, 7).Gap(2).FillWidth().Children(func() {
				ui.Text(c, p.Phrase).FontSize(12.5).FontWeight(600).SingleLine()
				meta := statusLabel(p.Status) + fmt.Sprintf(" · %d uses", p.UsageCount)
				if p.CategoryID != nil && categories[*p.CategoryID] != "" {
					meta = categories[*p.CategoryID] + " · " + meta
				}
				smallText(c, meta).FontSize(10.5).SingleLine().Tooltip(meta)
			})
		}).Grow(1).MinHeight(0).Padding(2, 0).Label("Phrase names")
		restore()
		if (list.Changed() || list.Submitted()) && m.chosen >= 0 && m.chosen < len(rows) {
			target := rows[m.chosen]
			if (m.current == nil || m.current.ID != target.ID) && m.flush() {
				m.load(target)
			}
		}
		label := phraseCount(len(rows))
		if n := len(m.data.Categories); m.group == "all" && n > 0 {
			if n == 1 {
				label += " · 1 category"
			} else {
				label += fmt.Sprintf(" · %d categories", n)
			}
		}
		smallText(c, label).FontSize(10.5).Padding(9, 6)
	})
}

func phraseCount(n int) string {
	if n == 1 {
		return "1 phrase"
	}
	return fmt.Sprintf("%d phrases", n)
}

func (m *phraseManager) showConfirmation(c *ui.Context) {
	if m.confirm == "" {
		return
	}
	title, detail := "Delete category?", "Its phrases will become uncategorized."
	if m.confirm == "phrase" {
		if m.current == nil || m.current.ID == nil {
			m.confirm = ""
			return
		}
		title = fmt.Sprintf("Delete “%s”?", m.current.Phrase)
		detail = "This removes the phrase from the database. Its usage history and any Chinese translation go with it."
	}
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		t := c.Theme()
		backdrop.Background(ui.RGB(0, 0, 0).Alpha(.38))
		panel.Width(340).Background(t.Surface).Border(1, t.Border).Radius(11).Padding(17, 18).Gap(10).
			Shadow(0, 12, 32, 0, ui.RGB(0, 0, 0).Alpha(.24)).Children(func() {
			ui.Text(c, title).FontWeight(600).FontSize(14).SingleLine().Tooltip(title)
			smallText(c, detail).FontSize(11.5).LineHeight(1.45)
			ui.Row(c).Gap(6).Justify(ui.End).Children(func() {
				managerAction(c, "Cancel", t.TextMuted, func() { m.confirm = "" })
				managerAction(c, "Delete", t.Danger, m.deleteConfirmed)
			})
		})
	})
	if !open {
		m.confirm = ""
	}
}

func (m *phraseManager) deleteConfirmed() {
	switch m.confirm {
	case "phrase":
		if m.current != nil && m.current.ID != nil && m.result(m.vault.store.Delete(m.current.ID)) {
			m.current = nil
			m.reload()
		}
	case "category":
		if id := m.categoryID(); id != nil && m.flush() && m.result(m.vault.store.DeleteCategory(*id)) {
			m.current, m.group = nil, "all"
			m.reload()
		}
	}
	m.confirm = ""
}
