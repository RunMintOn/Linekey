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
	panelSearchHeight   = 64
	panelResultHeight   = 40
	panelResultInset    = 14
	panelResultRadius   = 8
	panelFooterHeight   = 38
	panelFooterEntrance = 125 * time.Millisecond
	panelFooterExit     = 80 * time.Millisecond
	panelResultGlide    = 80 * time.Millisecond
	panelHoverFadeOut   = 60 * time.Millisecond
)

var panelFooterEase = ui.CubicBezier(.23, 1, .32, 1)
var panelResultEase = ui.CubicBezier(.2, .85, .3, 1)
var panelTabMotion = ui.Animation{Spring: ui.SpringOptions{Duration: panelResultGlide, Precision: .25}}

type panelResultMotion struct {
	point         ui.Point
	scroll        float32
	selection     int
	hoverRow      int
	hoverY        float32
	tabGlide      bool
	tabScrollGoal float32
}

type quickPanel struct {
	vault               *Vault
	openManager         func()
	openPermissionGuide func()
	onChange            func(id any)
	hide                func()
	invalidate          func()
	deliver             func(Phrase, string, func(error))
	query               string
	locale              string
	order               string
	dateLocale          string
	snippets            []Phrase
	results             []Phrase
	chosen              int
	list                ui.ListState
	resultScroll        ui.ScrollState
	revealResult        bool
	resultMotion        panelResultMotion
	input               ui.Handle
	pointerOrigin       ui.Point
	pointerInside       bool
	pointerFooter       bool
	snapFooter          bool
	footerOffset        float32
	permissionButton    ui.Handle
	status              string
	failed              bool
	insertionErr        error
	pasting             bool
	pending             *snippetInsertion
	deleteID            any
	insertion           *snippetInsertion
	edit                *panelEdit
}

type snippetInsertion struct {
	phrase       Phrase
	source       string
	clipboard    string
	fields       []insertField
	focus        []ui.Handle
	currentField int
}

func (p *quickPanel) prepareToShow() {
	p.pointerInside, p.pointerFooter = false, false
	p.snapFooter = true
	if p.edit != nil || p.insertion != nil {
		return
	}
	p.deleteID = nil
	var preferred any
	if p.insertionErr == nil {
		p.feedback(nil, "")
	} else if row, ok := p.selected(); ok {
		preferred = row.ID
	}
	p.list.Selected = &p.chosen
	p.locale = p.vault.text("language")
	p.order = p.vault.text("homeSortOrder")
	p.reload(preferred, 0)
	p.input.SelectAll()
}

func (p *quickPanel) reload(preferred any, fallback int) {
	rows, err := p.vault.search("")
	if err != nil {
		p.feedback(err, "")
	} else {
		p.snippets = rows
	}
	p.refresh()
	if i := slices.IndexFunc(p.results, func(row Phrase) bool { return row.ID == preferred }); i >= 0 {
		p.choose(i)
	} else {
		p.choose(fallback)
	}
}

func (p *quickPanel) refresh() {
	rows := p.snippets
	if query := strings.TrimSpace(p.query); strings.HasPrefix(query, "/") {
		var err error
		rows, err = p.vault.search(query)
		if err != nil {
			p.feedback(err, "")
		}
	}
	p.results = rankPhrases(rows, p.query, p.order, p.locale)
	p.choose(0)
}

func (p *quickPanel) choose(index int) {
	p.resultMotion.tabGlide = false
	if len(p.results) == 0 {
		p.chosen = -1
		return
	}
	p.chosen = max(0, min(index, len(p.results)-1))
	p.list.Choose(p.chosen)
	p.revealResult = true
}

func (p *quickPanel) selected() (Phrase, bool) {
	if p.chosen < 0 || p.chosen >= len(p.results) {
		return Phrase{}, false
	}
	return p.results[p.chosen], true
}

func (p *quickPanel) feedback(err error, success string) {
	p.failed = err != nil
	p.insertionErr = nil
	p.status = success
	if err != nil {
		p.status = err.Error()
	}
}

func (p *quickPanel) needsAccessibility() bool {
	return errors.Is(p.insertionErr, errAccessibility)
}

func (p *quickPanel) copy(row Phrase) {
	text := row.ExpandedText
	if row.IsSkill {
		var err error
		text, err = p.vault.insertionSource(row)
		if err != nil {
			p.feedback(err, "")
			return
		}
	}
	p.feedback(p.vault.sendSnippet(row, text, false), "Copied to clipboard")
	p.input.Focus()
}

func (p *quickPanel) insert() {
	row, ok := p.selected()
	if !ok || p.pasting {
		return
	}
	content, err := p.vault.insertionSource(row)
	if err != nil {
		p.feedback(err, "")
		return
	}
	insertion := &snippetInsertion{phrase: row, source: content}
	if !row.IsSkill {
		insertion.clipboard = readClipboardText()
		insertion.fields = insertFields(content)
	}
	if len(insertion.fields) > 0 {
		insertion.focus = make([]ui.Handle, len(insertion.fields))
		p.insertion = insertion
		insertion.focus[0].Focus()
	} else {
		p.paste(insertion)
	}
}

func (p *quickPanel) paste(insertion *snippetInsertion) {
	if p.pasting {
		return
	}
	p.pasting = true
	p.insertion, p.pending = nil, insertion
	p.input.Focus()
}

func (p *quickPanel) deliverPending() {
	insertion := p.pending
	p.pending = nil
	text := insertion.source
	if !insertion.phrase.IsSkill {
		text = expandPhrase(text, insertion.clipboard, p.dateLocale, time.Now(), insertion.fields)
	}
	p.deliver(insertion.phrase, text, func(err error) {
		p.pasting = false
		p.feedback(err, "")
		p.insertionErr = err
		if err != nil && len(insertion.fields) != 0 {
			p.insertion = insertion
			insertion.focus[insertion.currentField].Focus()
		} else if err != nil {
			p.input.Focus()
		}
		p.invalidate()
	})
}

func (p *quickPanel) view(c *ui.Context) {
	t := quickPanelTheme(c)
	p.dateLocale = c.Locale()
	if p.edit != nil {
		p.editView(c)
		return
	}
	if p.insertion != nil {
		p.fieldView(c)
		return
	}
	c.OnWindowShortcut(0, ui.KeyEscape, p.escape)
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, p.newSnippet)
	c.OnWindowShortcut(ui.Cmd, ui.KeyComma, p.manage)
	c.OnWindowShortcut(0, ui.KeyEnter, p.confirmOrInsert)
	c.OnWindowShortcut(ui.Alt, ui.KeyEnter, p.copySelected)
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, p.editSelected)
	c.OnWindowShortcut(ui.Cmd, ui.KeyBackspace, p.askDelete)
	c.OnWindowShortcut(ui.Cmd, ui.KeyDelete, p.askDelete)
	panel := ui.Column(c).Fill()
	hasQuery := strings.TrimSpace(p.query) != ""
	pinnedFooter := hasQuery || p.pasting || p.insertionErr != nil
	footerOpen, footerOpacity := p.footerMotion(c, panel, pinnedFooter)
	showFooter := footerOpen || footerOpacity > 0
	panel.Children(func() {
		ui.Row(c).Padding(15, 26).Gap(12).AlignItems(ui.Center).Height(panelSearchHeight).Children(func() {
			ui.TextInputBase(c, &p.query).Bind(&p.input).Grow(1).MinWidth(0).FontSize(19).FontWeight(500).
				LetterSpacing(-.15).CaretWidth(float32(p.vault.searchCaretWidth())).FocusRing(false).
				Placeholder("Search snippets").Label("Search snippets").AutoFocus().
				OnTextKey(p.searchKey).OnChange(p.searchChanged)
			if hasQuery {
				label := fmt.Sprintf("%d results", len(p.results))
				if len(p.results) == 1 {
					label = "1 result"
				}
				ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			} else if !showFooter && p.status != "" {
				p.statusText(c).MaxWidth(280)
			}
		})
		if len(p.results) == 0 {
			ui.Column(c).Grow(1).FillWidth().Center().Gap(5).Padding(14).Children(func() {
				title, hint := "No snippets yet", "Create a snippet to get started"
				if hasQuery {
					title, hint = fmt.Sprintf("No snippets match “%s”", p.query), "Try fewer characters, or clear the search"
				}
				ui.Text(c, title).FontSize(15).Bold().SingleLine().MaxWidth(680)
				ui.Text(c, hint).FontSize(12).TextColor(t.TextMuted)
			})
		} else {
			_, height := c.Size()
			listSpace := int(height) - panelSearchHeight
			if showFooter {
				listSpace -= panelFooterHeight
			}
			p.resultList(c, t, float32(listSpace/panelResultHeight*panelResultHeight))
			ui.Box(c).Grow(1)
		}
		if showFooter {
			p.footer(c).Opacity(footerOpacity).Translate(0, p.footerOffset).
				Disabled(!footerOpen).DimDisabled(false)
		}
	})
	// Build the busy state before delivery switches focus to the previous app.
	if p.pending != nil {
		p.deliverPending()
	}
}

func (p *quickPanel) footerMotion(c *ui.Context, panel ui.Element, pinned bool) (open bool, opacity float32) {
	x, y, over := panel.PointerPosition()
	if over {
		if !p.pointerInside {
			p.pointerOrigin = ui.Point{X: x, Y: y}
		}
		dx, dy := x-p.pointerOrigin.X, y-p.pointerOrigin.Y
		p.pointerFooter = p.pointerFooter || dx*dx+dy*dy >= 8*8
	} else {
		p.pointerFooter = false
	}
	p.pointerInside = over

	open = pinned || p.pointerFooter
	// Reopening and keyboard-driven pinning update the layout in one frame.
	switch {
	case pinned || p.snapFooter:
		if open {
			opacity = 1
		}
		panel.Jump("footer", opacity)
	case open:
		opacity = panel.AnimateTo("footer", 1, ui.Animation{Duration: panelFooterEntrance, Ease: panelFooterEase, NonMotion: true})
	default:
		opacity = panel.AnimateTo("footer", 0, ui.Animation{Duration: panelFooterExit, Ease: ui.EaseIn, NonMotion: true})
	}
	p.snapFooter = pinned
	if c.Preferences().ReduceMotion {
		p.footerOffset = 0
	} else if open {
		p.footerOffset = 4 * (1 - opacity)
	}
	return open, opacity
}

func (p *quickPanel) manage() {
	if !p.pasting && p.openManager != nil {
		p.openManager()
	}
}

func (p *quickPanel) escape() {
	switch {
	case p.pasting:
		return
	case p.deleteID != nil:
		p.deleteID = nil
	case p.query != "":
		p.query = ""
		p.searchChanged()
	default:
		p.hide()
	}
	p.input.Focus()
}

func (p *quickPanel) searchChanged() {
	p.deleteID = nil
	p.feedback(nil, "")
	p.refresh()
}

func (p *quickPanel) searchKey(k ui.TextKey) bool {
	var action func()
	switch {
	case k.Key == ui.KeyEnter:
		switch k.Mods {
		case 0:
			action = p.confirmOrInsert
		case ui.Alt:
			action = p.copySelected
		case ui.Cmd:
			action = p.editSelected
		}
	case k.Mods == ui.Cmd && (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete):
		action = p.askDelete
	case k.Mods == 0 && k.Key == ui.KeyEscape:
		action = p.escape
	case k.Mods == 0 && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) && p.deleteID != nil:
		action = func() { p.deleteID = nil }
	case k.Mods == 0 && (k.Key == ui.KeyUp || k.Key == ui.KeyDown):
		action = func() {
			p.deleteID = nil
			if k.Key == ui.KeyUp {
				p.choose(p.chosen - 1)
			} else {
				p.choose(p.chosen + 1)
			}
		}
	case k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift):
		action = func() {
			if p.needsAccessibility() {
				p.permissionButton.Focus()
				return
			}
			p.deleteID = nil
			n := len(p.results)
			if n == 0 {
				return
			}
			step := 1
			if k.Mods == ui.Shift {
				step = -1
			}
			next := p.chosen + step
			p.choose((next + n) % n)
			p.resultMotion.tabGlide = next >= 0 && next < n
		}
	}
	if action == nil {
		return false
	}
	if text := k.Text(); text != p.query {
		k.SetText(text)
		p.searchChanged()
	}
	action()
	if p.query != k.Text() {
		k.SetText(p.query)
	}
	return true
}

func (p *quickPanel) copySelected() {
	if row, ok := p.selected(); ok && !p.pasting && p.deleteID == nil {
		p.copy(row)
	}
}

func (p *quickPanel) editSelected() {
	if row, ok := p.selected(); ok {
		p.startEdit(row)
	}
}

func (p *quickPanel) askDelete() {
	if row, ok := p.selected(); ok && !row.IsSkill && !p.pasting {
		p.deleteID = row.ID
		p.input.Focus()
	}
}

func (p *quickPanel) confirmOrInsert() {
	if p.deleteID == nil {
		p.insert()
		return
	}
	id := p.deleteID
	p.deleteID = nil
	if err := p.vault.store.Delete(id); err != nil {
		p.feedback(err, "")
	} else {
		p.feedback(nil, "Snippet deleted")
		p.reload(nil, p.chosen)
		if p.onChange != nil {
			p.onChange(id)
		}
	}
	p.input.Focus()
}

func (p *quickPanel) resultList(c *ui.Context, t *ui.Theme, height float32) {
	// List owns native selection and scrolling. The panel supplies its fills.
	listTheme := *t
	listTheme.Accent = ui.Transparent
	listTheme.InactiveAccent = ui.Transparent
	listTheme.SurfaceHover = ui.Transparent
	listTheme.Radius = panelResultRadius
	c.SetTheme(&listTheme)
	p.list.Key = func(i int) any { return p.results[i].ID }
	p.list.Label = func(i int) string { return p.results[i].Phrase }
	revealing := p.revealResult
	tabGlide := revealing && p.resultMotion.tabGlide
	if revealing {
		p.revealSelectedRow(height, tabGlide)
		p.revealResult = false
		p.resultMotion.tabGlide = false
	}
	list := ui.List(c, &p.list, len(p.results)).Height(height).Shrink(0).Padding(0, panelResultInset).
		TrackScroll(&p.resultScroll).ScrollSnap(ui.SnapMandatory).Label("Search results")
	list.Rows(func(item ui.ListRow) {
		row := p.results[item.Index]
		c := item.Context
		confirming := row.ID == p.deleteID
		content := ui.Row(c).Height(panelResultHeight).FillWidth().Padding(0, 12).AlignItems(ui.Center).Radius(panelResultRadius).
			SnapAlign(ui.Start)
		if confirming {
			content.Background(t.Background.Mix(t.Accent, .12))
		}
		content.Children(func() {
			if item.Selected() {
				ui.Box(c).Absolute().Left(4).Top(13).Size(2, 14).Radius(1).Background(t.Accent)
			}
			text := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Baseline).Gap(10).Clip()
			text.Children(func() {
				primary := t.Background.Mix(t.Text, .84)
				if item.Selected() {
					primary = t.Text
				}
				ui.Text(c, row.Phrase).FontSize(13.5).FontWeight(600).TextColor(primary).SingleLine().MaxWidthPercent(100).Shrink(0)
				if !confirming {
					ui.Text(c, previewLine(row.ExpandedText)).FontSize(11.5).TextColor(t.TextMuted).SingleLine().Grow(1).MinWidth(0).Basis(0)
				}
			})
			if row.IsSkill {
				label := "Skill"
				if row.Mismatch {
					label = "Skill · name mismatch"
				}
				ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			}
			if confirming {
				ui.Row(c).Shrink(0).Padding(0, 0, 0, 12).Gap(12).AlignItems(ui.Center).Children(func() {
					c.SetTheme(t)
					panelAction(c, "↵", "Delete snippet", true, false, false, p.confirmOrInsert)
					panelAction(c, "esc", "Cancel", false, false, false, p.escape)
					c.SetTheme(&listTheme)
				})
			}
		})
	})
	list.OnChange(func() {
		p.deleteID = nil
		p.input.Focus()
	}).OnSubmit(func() {
		if p.deleteID == nil {
			p.insert()
		}
	})
	p.drawResultFills(list, t, height, revealing, tabGlide)
	c.SetTheme(t)
}

func (p *quickPanel) revealSelectedRow(height float32, tabGlide bool) {
	scroll := &p.resultScroll
	top := float32(p.chosen * panelResultHeight)
	base := scroll.Y
	if tabGlide {
		if scroll.Scrolling() {
			base = p.resultMotion.tabScrollGoal
		}
		goal := min(max(base, top+panelResultHeight-height), top)
		if goal != base {
			p.resultMotion.tabScrollGoal = goal
			scroll.ScrollTo(0, goal, panelTabMotion)
		}
		return
	}
	if scroll.Scrolling() {
		// Replace the tracked scroll state to stop a pending Tab glide.
		*scroll = ui.ScrollState{}
	}
	scroll.Y = min(max(base, top+panelResultHeight-height), top)
}

func (p *quickPanel) drawResultFills(list ui.Element, t *ui.Theme, height float32, revealing, tabGlide bool) {
	motion := &p.resultMotion
	scroll := p.resultScroll.Y
	selectionChanged := revealing || p.chosen != motion.selection
	scrolled := scroll != motion.scroll
	target := float32(p.chosen * panelResultHeight)
	if !tabGlide && (selectionChanged || scrolled && !p.resultScroll.Scrolling()) {
		list.Jump("selectionY", target)
	}
	selectedY := list.AnimateTo("selectionY", target, panelTabMotion)
	hoverOpacity := p.resultHoverOpacity(list, height, selectionChanged || scrolled)
	hoverY := motion.hoverY
	motion.scroll, motion.selection = scroll, p.chosen

	selected := p.chosen >= 0
	selectedColor := t.Background.Mix(t.Text, .07)
	hoverColor := t.Text.Alpha(.04 * hoverOpacity)
	list.Draw(func(painter *ui.Painter, viewport ui.Rect) {
		liveScroll := p.resultScroll.Y
		painter.Clip(viewport, 0, func() {
			fill := func(y float32, color ui.Color) {
				painter.Fill(ui.Rect{X: viewport.X + panelResultInset, Y: viewport.Y + y - liveScroll,
					W: viewport.W - 2*panelResultInset, H: panelResultHeight}, color, panelResultRadius)
			}
			if liveScroll == scroll && hoverOpacity > 0 {
				fill(hoverY, hoverColor)
			}
			if selected {
				fill(selectedY, selectedColor)
			}
		})
	})
}

func (p *quickPanel) resultHoverOpacity(list ui.Element, height float32, clear bool) float32 {
	x, y, over := list.PointerPosition()
	width := list.Bounds().W
	over = over && x >= panelResultInset && x < width-panelResultInset && y < height
	point := ui.Point{X: -1, Y: -1}
	if over {
		point = ui.Point{X: x, Y: y}
	}
	motion := &p.resultMotion
	previous := motion.hoverRow
	switch {
	case clear || !over:
		motion.hoverRow = -1
	case point != motion.point:
		motion.hoverRow = int((y + p.resultScroll.Y) / panelResultHeight)
		if motion.hoverRow >= len(p.results) || motion.hoverRow == p.chosen {
			motion.hoverRow = -1
		}
	}
	motion.point = point
	if clear {
		return list.Jump("hoverOpacity", 0)
	}

	if motion.hoverRow >= 0 {
		target := float32(motion.hoverRow * panelResultHeight)
		if previous < 0 {
			list.Jump("hoverY", target)
		}
		motion.hoverY = list.AnimateWith("hoverY", target, panelResultGlide, panelResultEase)
		return list.AnimateTo("hoverOpacity", 1, ui.Animation{Duration: panelResultGlide, NonMotion: true})
	}
	return list.AnimateTo("hoverOpacity", 0, ui.Animation{Duration: panelHoverFadeOut, Ease: ui.EaseIn, NonMotion: true})
}
