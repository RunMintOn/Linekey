package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func addSnippet(t *testing.T, v *Vault, name, body, format string) int64 {
	t.Helper()
	id, err := v.store.Save(Phrase{Phrase: name, ExpandedText: body, Type: format, Status: "stable"})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func clickNative(t *testing.T, s *ui.Tester, label string) {
	t.Helper()
	if err := s.Click(label); err != nil {
		t.Fatal(err)
	}
}

func saveNativeScreenshot(t *testing.T, s *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("CARET_TEST_SCREENSHOTS")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, s.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestNativeQuickPanelCompositionAndInsertion(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "邮件 A", "Unselected", "plain")
	id := addSnippet(t, v, "邮件 B", "Hello **{{input:Name=Lin}}**", "markdown")
	addSnippet(t, v, "Meeting notes", "Details", "plain")

	var delivered Phrase
	var output string
	previousClipboard := readClipboardText
	t.Cleanup(func() { readClipboardText = previousClipboard })
	readClipboardText = func() string { return "clipboard" }
	p := &quickPanel{vault: v, invalidate: func() {}, hide: func() {},
		deliver: func(p Phrase, text string, done func(error)) {
			delivered, output = p, text
			done(nil)
		}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	saveNativeScreenshot(t, s, "quick-panel")
	if active, noIME := s.TextInputActive(); !active || noIME {
		t.Fatalf("search not ready for text input: %v, %v", active, noIME)
	}
	s.Compose("youjian", 7)
	s.Key(0, ui.KeyEnter)
	if delivered.ID != nil || p.insertion != nil {
		t.Fatal("confirming composition inserted a snippet")
	}
	s.Type("邮件")
	if len(p.results) != 2 || p.query != "邮件" {
		t.Fatalf("committed query %q returned %v", p.query, p.results)
	}
	s.Key(0, ui.KeyDown)
	if p.chosen != 1 {
		t.Fatal("Down did not move the selection")
	}
	s.Key(0, ui.KeyUp)
	s.Key(0, ui.KeyTab)
	s.Key(0, ui.KeyEnter)
	if p.insertion == nil || delivered.ID != nil {
		t.Fatalf("expected prompt for the second result, chose %d with output %q", p.chosen, output)
	}
	saveNativeScreenshot(t, s, "dynamic-prompt")
	s.Command("selectAll")
	s.Type("Mei")
	s.Key(0, ui.KeyEnter)
	if delivered.ID != id || output != "Hello **Mei**" {
		t.Fatalf("inserted %v with %q", delivered.ID, output)
	}
	if html := clipboardHTML(delivered.Type, output); !strings.Contains(html, "<b>Mei</b>") {
		t.Fatalf("lost Markdown formatting: %s", html)
	}
	clickNative(t, s, "Insert")
	if p.insertion == nil {
		t.Fatal("clicking Insert did not open the dynamic prompt")
	}
}

func TestNativeQuickPanelReopensWithSelectedQuery(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "FS", "First match", "plain")
	addSnippet(t, v, "FS example", "Second match", "plain")
	addSnippet(t, v, "Other", "Another snippet", "plain")
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }

	var inserted []string
	p := &quickPanel{vault: v, invalidate: func() {}, deliver: func(_ Phrase, text string, done func(error)) {
		inserted = append(inserted, text)
		done(nil)
	}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	reopen := func() {
		s.SetFocused(false)
		s.SetWindowHidden(true)
		p.prepareToShow()
		s.SetWindowHidden(false)
		s.SetFocused(true)
	}
	s.Type("FS")
	s.Key(0, ui.KeyEnter)
	reopen()
	if p.query != "FS" || len(p.results) != 2 || !s.Focused("Search snippets") {
		t.Fatalf("reopened search should show both matches for FS, got %q and %d matches", p.query, len(p.results))
	}
	s.Key(0, ui.KeyEnter)
	if len(inserted) != 2 || inserted[0] != "First match" || inserted[1] != "First match" {
		t.Fatalf("Enter should repeat the insertion, got %q", inserted)
	}

	s.Key(0, ui.KeyDown)
	reopen()
	if row, ok := p.selected(); !ok || row.Phrase != "FS" {
		t.Fatalf("reopened search should select the first match, got %q", row.Phrase)
	}
	s.Type("Other")
	if row, ok := p.selected(); p.query != "Other" || !ok || row.Phrase != "Other" {
		t.Fatalf("typing should replace the query and update the results, got %q and %q", p.query, row.Phrase)
	}
	reopen()
	if p.query != "Other" {
		t.Fatalf("reopened search lost a query used without insertion: %q", p.query)
	}
	s.Key(0, ui.KeyEscape)
	reopen()
	if p.query != "" || len(p.results) != 3 {
		t.Fatalf("reopened search should stay cleared, got %q and %d results", p.query, len(p.results))
	}
}

func TestNativeQuickPanelReopensInCurrentForm(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Greeting", "Hello {{input:Name}} from {{input:Place}}", "plain")
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }

	var inserted string
	p := &quickPanel{vault: v, invalidate: func() {}, deliver: func(_ Phrase, text string, done func(error)) {
		inserted = text
		done(nil)
	}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	reopen := func() {
		s.SetFocused(false)
		s.SetWindowHidden(true)
		p.prepareToShow()
		s.SetWindowHidden(false)
		s.SetFocused(true)
	}

	s.Key(ui.Cmd, ui.KeyN)
	s.Type("Draft")
	clickNative(t, s, "Content")
	s.Type("First")
	reopen()
	s.Type(" second")
	if p.edit == nil || p.edit.draft.Phrase != "Draft" || p.edit.draft.ExpandedText != "First second" {
		t.Fatalf("reopened editor should keep the draft and the content field focused, got %+v", p.edit)
	}
	s.Key(ui.Cmd, ui.KeyEnter)

	s.Type("Greeting")
	s.Key(0, ui.KeyEnter)
	s.Type("Lin")
	s.Key(0, ui.KeyEnter)
	s.Type("Tai")
	reopen()
	s.Type("pei")
	s.Key(0, ui.KeyEnter)
	if inserted != "Hello Lin from Taipei" {
		t.Fatalf("reopened variable form should keep both values and finish the insertion, got %q", inserted)
	}
}

func TestNativeQuickPanelActions(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Alpha notes", "Neutral sample text for the first row", "plain")
	second := addSnippet(t, v, "Beta notes", strings.Repeat("More details. ", 16), "plain")
	addSnippet(t, v, "Gamma notes", "Yet another example", "plain")
	for i := range 10 {
		title := fmt.Sprintf("Sample snippet %02d", i+1)
		if i == 2 {
			title += " · " + strings.Repeat("Long title for testing truncation ", 5)
		}
		addSnippet(t, v, title, "A neutral preview for a full result list.", "plain")
	}
	var clipboard string
	old := writeClipboard
	t.Cleanup(func() { writeClipboard = old })
	writeClipboard = func(text, _ string) error {
		clipboard = text
		return nil
	}
	var hidden, managed int
	p := &quickPanel{vault: v, hide: func() { hidden++ }, openManager: func() { managed++ }}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	title, hasTitle := s.Find("Alpha notes")
	preview, hasPreview := s.Find("Neutral sample text for the first row")
	if !hasTitle || !hasPreview || preview.X <= title.X+30 ||
		preview.Y < title.Y || preview.Y+preview.H > title.Y+title.H {
		t.Fatalf("preview should be inline to the right of the title: title %v, preview %v", title, preview)
	}
	saveNativeScreenshot(t, s, "panel-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-dark")
	v.config[panelFooterStyle] = "keycaps"
	s.Frame()
	saveNativeScreenshot(t, s, "panel-dark-keycaps")
	s.SetDark(false)
	saveNativeScreenshot(t, s, "panel-light-keycaps")

	s.Key(ui.Alt, ui.KeyEnter)
	if clipboard != "Neutral sample text for the first row" {
		t.Fatalf("Option+Enter copied %q", clipboard)
	}
	s.Key(ui.Cmd, ui.KeyComma)
	if managed != 1 {
		t.Fatal("Command+Comma did not open Manage")
	}
	s.Type("notes")
	s.Key(0, ui.KeyTab)
	if row, ok := p.selected(); !ok || row.ID != second || !s.Focused("Search snippets") {
		t.Fatalf("Tab did not advance while keeping the search focused: %v", row.ID)
	}
	s.Type(" missing")
	if len(p.results) != 0 || p.query != "notes missing" {
		t.Fatalf("typing after Tab did not reach search: %q", p.query)
	}
	saveNativeScreenshot(t, s, "panel-empty-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-empty-dark")
	s.SetDark(false)
	s.Key(0, ui.KeyEscape)
	if p.query != "" || hidden != 0 {
		t.Fatal("Escape should clear the query first")
	}
	s.Key(0, ui.KeyEscape)
	if hidden != 1 {
		t.Fatal("Escape with no query should close the panel")
	}
	s.Type("beta")
	s.Key(ui.Cmd, ui.KeyBackspace)
	if p.query != "beta" || p.deleteID != second {
		t.Fatal("Command+Backspace should arm the selected row without erasing the search")
	}
	saveNativeScreenshot(t, s, "panel-delete-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-delete-dark")
	s.Key(0, ui.KeyDown)
	if p.deleteID != nil {
		t.Fatal("an arrow should cancel delete")
	}
	if _, err := v.store.Find("id", second); err != nil {
		t.Fatal(err)
	}
	s.Key(ui.Cmd, ui.KeyBackspace)
	s.Key(0, ui.KeyEnter)
	if _, err := v.store.Find("id", second); err == nil || len(p.results) != 0 || p.query != "beta" {
		t.Fatal("confirmed delete did not remove the row and preserve the query")
	}
}

func TestNativeQuickPanelHoverGlidesAndHandsOffToSelection(t *testing.T) {
	v := testVault(t)
	for _, title := range []string{"Alpha", "Beta", "Gamma"} {
		addSnippet(t, v, title, "Preview", "plain")
	}
	p := &quickPanel{vault: v}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.SetDark(false)
	beta, _ := s.Find("Beta")
	gamma, _ := s.Find("Gamma")
	y := int((beta.Y + gamma.Y + beta.H) / 2)
	const x = 500
	idle := s.Image().RGBAAt(x, y-2)
	s.Move(x, float32(y-10))
	s.Advance(100 * time.Millisecond)
	hover := s.Image().RGBAAt(x, y-2)
	if hover == idle || p.chosen != 0 {
		t.Fatal("hover should add a fill without moving the keyboard selection")
	}
	s.Move(x, float32(y+10))
	s.Advance(20 * time.Millisecond)
	frame := s.Image()
	if frame.RGBAAt(x, y-2) == idle || frame.RGBAAt(x, y+2) == idle {
		t.Fatal("the hover fill should span both rows while gliding")
	}
	saveNativeScreenshot(t, s, "panel-hover-gliding")
	s.ClickAt(x, float32(y+10))
	frame = s.Image()
	if p.chosen != 2 || frame.RGBAAt(x, y-2) != idle || frame.RGBAAt(x, y+2).R >= hover.R {
		t.Fatal("clicking during a glide should replace it with selection immediately")
	}
	saveNativeScreenshot(t, s, "panel-hover-selected")
}

func TestNativeQuickPanelTabSelectionGlidesWithoutDelayingInsert(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Alpha", "First", "plain")
	second := addSnippet(t, v, "Beta", "Second", "plain")
	addSnippet(t, v, "Gamma", "Third", "plain")
	clipboard := readClipboardText
	t.Cleanup(func() { readClipboardText = clipboard })
	readClipboardText = func() string { return "" }
	var inserted any
	p := &quickPanel{vault: v, invalidate: func() {}, deliver: func(row Phrase, _ string, done func(error)) {
		inserted = row.ID
		done(nil)
	}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.SetDark(false)
	list, _ := s.Find("Search results")
	y := int(list.Y)
	const x = 500
	initial := s.Image()
	selected, idle := initial.RGBAAt(x, y+20), initial.RGBAAt(x, y+60)
	marker := initial.RGBAAt(18, y+20)

	s.KeyDown(ui.KeyTab)
	if s.Image().RGBAAt(18, y+60) != marker || !s.Focused("Search snippets") {
		t.Fatal("Tab should move the marker immediately and leave focus in search")
	}
	s.Key(0, ui.KeyEnter)
	if inserted != second {
		t.Fatalf("Enter should insert the new selection during the glide, got %v", inserted)
	}
	s.Advance(20 * time.Millisecond)
	frame := s.Image()
	if frame.RGBAAt(x, y+38) != selected || frame.RGBAAt(x, y+42) != selected {
		t.Fatal("the selection fill should span both rows mid-glide")
	}
	saveNativeScreenshot(t, s, "panel-tab-gliding")

	s.KeyRepeat(0, ui.KeyTab)
	frame = s.Image()
	if p.chosen != 2 || frame.RGBAAt(x, y+38) != selected || frame.RGBAAt(x, y+100) != idle {
		t.Fatal("a repeated Tab should select the next row while continuing from the moving fill")
	}
	s.Advance(150 * time.Millisecond)
	frame = s.Image()
	if frame.RGBAAt(x, y+60) != idle || frame.RGBAAt(x, y+100) != selected {
		t.Fatal("the fill should settle on the latest selection")
	}
	s.KeyRepeat(0, ui.KeyTab)
	s.KeyUp(ui.KeyTab)
	frame = s.Image()
	if frame.RGBAAt(x, y+20) != selected || frame.RGBAAt(x, y+100) != idle {
		t.Fatal("Tab should jump directly from the last row to the first")
	}
}

func TestNativeQuickPanelTabRepeatScrollsPastViewport(t *testing.T) {
	v := testVault(t)
	for i := range 18 {
		addSnippet(t, v, fmt.Sprintf("Result %02d", i), "Preview", "plain")
	}
	p := &quickPanel{vault: v}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.SetDark(false)
	rowY := func() float32 {
		row, ok := s.Find("Result 04")
		if !ok {
			t.Fatal("expected a visible reference row")
		}
		return row.Y
	}

	s.KeyDown(ui.KeyTab)
	for range 9 {
		s.KeyRepeat(0, ui.KeyTab)
		s.Advance(30 * time.Millisecond)
	}
	before := rowY()
	s.KeyRepeat(0, ui.KeyTab)
	if p.chosen != 11 || rowY() != before {
		t.Fatal("the selection should advance as the viewport starts from its current position")
	}
	s.Advance(20 * time.Millisecond)
	during := rowY()
	if during >= before || during <= before-40 {
		t.Fatal("the results should be partway through a one-row scroll")
	}
	saveNativeScreenshot(t, s, "panel-tab-scrolling")
	s.KeyRepeat(0, ui.KeyTab)
	if afterRepeat := rowY(); p.chosen != 12 || afterRepeat > during || afterRepeat <= before-40 {
		t.Fatalf("the next repeat should continue the in-flight scroll, got row %d at %v (was %v)", p.chosen, afterRepeat, during)
	}
	s.KeyUp(ui.KeyTab)
	s.Advance(150 * time.Millisecond)
	if settled := rowY(); settled != before-80 {
		t.Fatalf("the viewport should settle two rows down after release, got %v from %v", settled, before)
	}
}

func TestNativeQuickPanelActionPress(t *testing.T) {
	var clicked int
	s := ui.NewTester(func(c *ui.Context) {
		panelAction(c, "⌥↵", "Copy", false, false, false, func() { clicked++ })
	}, 160, 40)
	s.SetDark(false)
	b, _ := s.Find("Copy")
	x, y := b.X+b.W/2, b.Y+b.H/2
	fill := func() uint8 { return s.Image().RGBAAt(int(x), int(b.Y+2)).R }
	s.Move(x, y)
	s.Advance(100 * time.Millisecond)
	hover := fill()
	s.Press(x, y)
	pressed := fill()
	if pressed >= hover {
		t.Fatal("press should immediately deepen the button fill")
	}
	saveNativeScreenshot(t, s, "panel-action-pressed")
	s.Release(x, y)
	s.Advance(20 * time.Millisecond)
	if released := fill(); released <= pressed || released >= hover || clicked != 1 {
		t.Fatalf("release should ease back and click once: hovered %v, pressed %v, released %v, clicks %v", hover, pressed, released, clicked)
	}
}

func TestNativeQuickPanelFooterReveal(t *testing.T) {
	v := testVault(t)
	for i := range 15 {
		addSnippet(t, v, fmt.Sprintf("Result %02d", i), "Preview text", "plain")
	}
	p := &quickPanel{vault: v}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	check := func(footer bool, height float32) {
		t.Helper()
		list, found := s.Find("Search results")
		_, hasActions := s.Find("Insert")
		if !found || list.H != height || hasActions != footer {
			t.Fatalf("results height %v, footer %v; want %v, %v", list.H, hasActions, height, footer)
		}
	}
	check(false, 440)
	saveNativeScreenshot(t, s, "panel-footer-collapsed")
	s.Move(220, 100)
	s.Move(223, 100)
	check(false, 440)
	s.Move(230, 100)
	check(true, 400)
	s.Advance(125 * time.Millisecond)
	check(true, 400)
	saveNativeScreenshot(t, s, "panel-footer-revealed")

	p.prepareToShow()
	s.Frame()
	check(false, 440) // The pointer is still inside, with no movement since reopening.
	s.Move(242, 100)
	check(true, 400)
	s.Advance(125 * time.Millisecond)
	s.Move(-1, 100)
	s.Advance(40 * time.Millisecond)
	check(true, 400)
	saveNativeScreenshot(t, s, "panel-footer-fading")
	s.Advance(60 * time.Millisecond)
	check(false, 440)

	s.Type("Result")
	check(true, 400)
	s.Move(220, 100)
	s.Move(230, 100)
	s.Move(-1, 100)
	check(true, 400)
	s.Key(0, ui.KeyEscape)
	check(false, 440)

	for range 11 {
		s.Key(0, ui.KeyDown)
	}
	list, _ := s.Find("Search results")
	selected, found := s.Find("Result 11")
	if !found || selected.Y < list.Y || selected.Y+selected.H > list.Y+list.H {
		t.Fatalf("keyboard selection should scroll into view, got %v", selected)
	}
	p.prepareToShow()
	s.Frame()

	// A stopped trackpad scroll should leave the results on a row boundary.
	s.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	first, _ := s.Find("Result 00")
	s.Scroll(220, 100, 0, 27)
	s.Advance(time.Second)
	next, found := s.Find("Result 01")
	if !found || next.Y != first.Y {
		t.Fatalf("scroll should settle with Result 01 at %v, got %v", first.Y, next.Y)
	}
}

func TestNativeQuickPanelShortcutAlignment(t *testing.T) {
	for _, keycaps := range []bool{false, true} {
		t.Run(fmt.Sprintf("keycaps=%t", keycaps), func(t *testing.T) {
			s := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Height(22).AlignItems(ui.Center).Children(func() {
					panelAction(c, "⌘N", "New", false, false, keycaps, nil)
					ui.Text(c, "Reference").FontSize(11).SingleLine()
				})
			}, 160, 40)
			key, hasKey := s.Find("⌘N")
			reference, hasReference := s.Find("Reference")
			if !hasKey || !hasReference || key.Y != reference.Y || key.H != reference.H {
				t.Fatalf("shortcut text should align with the label's text line: shortcut %v, reference %v", key, reference)
			}
		})
	}
}

func TestNativeQuickPanelEditsInPlace(t *testing.T) {
	v := testVault(t)
	category, err := v.store.AddCategory("Examples")
	if err != nil {
		t.Fatal(err)
	}
	id, err := v.store.Save(Phrase{
		Phrase: "Planning notes", ExpandedText: "# Notes", Type: "mdwysiwyg", Status: "stable",
		CategoryID: &category, Note: "A private note", Translation: "笔记", TranslationSource: "# Notes",
	})
	if err != nil {
		t.Fatal(err)
	}
	manager := &phraseManager{vault: v}
	manager.open(id, "")
	p := &quickPanel{vault: v, onChange: manager.snippetChanged}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Type("Planning")
	s.Key(ui.Cmd, ui.KeyEnter)
	if p.edit == nil || !s.Focused("Title") {
		t.Fatal("Command+Enter did not focus the same-window editor")
	}
	saveNativeScreenshot(t, s, "panel-edit-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-edit-dark")
	clickNative(t, s, "Content")
	s.Command("selectAll")
	s.Type("# Revised")
	s.Key(0, ui.KeyEscape)
	if _, ok := s.Find("Discard unsaved changes?"); !ok {
		t.Fatal("leaving a changed form must confirm")
	}
	if !s.Focused("Keep editing") {
		t.Fatal("confirmation should focus the action that preserves the draft")
	}
	saveNativeScreenshot(t, s, "panel-discard-dark")
	s.Key(0, ui.KeyEscape)
	if !s.Focused("Content") {
		t.Fatal("keeping the draft should restore focus to the previous field")
	}
	clickNative(t, s, "Status")
	clickNative(t, s, "Iterating")
	clickNative(t, s, "Title")
	s.Key(ui.Cmd, ui.KeyEnter)
	if p.edit != nil || p.query != "Planning" || !s.Focused("Search snippets") {
		t.Fatal("save did not restore search")
	}
	saved, err := v.store.Find("id", id)
	if err != nil || saved.ExpandedText != "# Revised" || saved.Status != "iterating" || saved.Type != "mdwysiwyg" ||
		saved.CategoryID == nil || *saved.CategoryID != category || saved.Note != "A private note" || saved.Translation != "笔记" {
		t.Fatalf("panel edit saved wrong data: %#v, %v", saved, err)
	}
	if manager.current == nil || manager.current.ExpandedText != "# Revised" {
		t.Fatal("the same snippet already open in Manage kept stale content")
	}
	s.Key(ui.Cmd, ui.KeyN)
	if p.edit == nil || !s.Focused("Title") {
		t.Fatal("Command+N did not open a blank form")
	}
	saveNativeScreenshot(t, s, "panel-new-dark")
	s.SetDark(false)
	saveNativeScreenshot(t, s, "panel-new-light")
	s.Type("Throwaway")
	clickNative(t, s, "Back")
	clickNative(t, s, "Discard")
	if _, ok := s.Find("Discard unsaved changes?"); ok || !s.Focused("Search snippets") {
		t.Fatal("discard did not return to search")
	}
	if _, err := v.store.Find("phrase", "Throwaway"); err == nil {
		t.Fatal("a discarded form was saved")
	}
	s.Key(ui.Cmd, ui.KeyN)
	s.Type("Planning agenda")
	clickNative(t, s, "Content")
	s.Type("First line")
	s.Key(0, ui.KeyEnter)
	s.Type("Second line")
	s.Key(ui.Cmd, ui.KeyEnter)
	created, err := v.store.Find("phrase", "Planning agenda")
	if err != nil || created.Status != "iterating" || created.Type != "plain" || created.ExpandedText != "First line\nSecond line" {
		t.Fatalf("new snippet was not saved correctly: %#v, %v", created, err)
	}
}

func TestNativeQuickPanelTitleValidation(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Existing", "Details", "plain")
	p := &quickPanel{vault: v}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Key(ui.Cmd, ui.KeyN)
	clickNative(t, s, "Content")
	s.Key(ui.Cmd, ui.KeyEnter)
	if !s.HasText("Enter a title") || !s.Focused("Title") {
		t.Fatal("saving without a title should explain the requirement and focus the title")
	}
	s.Type("Existing")
	s.Key(ui.Cmd, ui.KeyEnter)
	if !s.HasText("Use a different title") || !s.Focused("Title") {
		t.Fatal("saving a duplicate title should help the user resolve the conflict")
	}
	s.Command("selectAll")
	s.Type("New title")
	if s.HasText("Use a different title") {
		t.Fatal("the old title error should clear when the field changes")
	}
	s.Key(ui.Cmd, ui.KeyEnter)
	if _, err := v.store.Find("phrase", "New title"); err != nil {
		t.Fatal(err)
	}
}

func TestNativeQuickPanelPastePermissionKeyboardRecovery(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Greeting", "Hello", "plain")
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }
	var guideOpens int
	p := &quickPanel{vault: v, invalidate: func() {},
		openPermissionGuide: func() { guideOpens++ },
		deliver:             func(_ Phrase, _ string, done func(error)) { done(errAccessibility) },
	}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Key(0, ui.KeyEnter)
	s.Key(0, ui.KeyTab)
	if !s.Focused("Open Settings") {
		t.Fatal("Tab must reach the paste permission action")
	}
	s.Key(0, ui.KeyEnter)
	if guideOpens != 1 {
		t.Fatal("Enter on Open Settings did not open the permission guide")
	}
}

func TestNativeQuickPanelFieldFlowAndPasteStates(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Interview questions", "{{input:Name=Lin}} / {{select:Tone=Direct,Kind}} / {{textarea:Notes=Details}}", "plain")
	var sent string
	var pending func(error)
	deliveries, guideOpens := 0, 0
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }
	p := &quickPanel{vault: v, invalidate: func() {}, openPermissionGuide: func() { guideOpens++ }, deliver: func(_ Phrase, text string, done func(error)) {
		sent, pending, deliveries = text, done, deliveries+1
	}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Key(0, ui.KeyEnter)
	if !s.Focused("Name") {
		t.Fatal("first dynamic field should take focus")
	}
	if !s.HasText("Next field") || s.HasText("New line") {
		t.Fatal("a single-line field before the last should show the next-field hint")
	}
	saveNativeScreenshot(t, s, "panel-fields-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-fields-dark")
	s.Command("selectAll")
	s.Type("Mei")
	s.Key(0, ui.KeyEnter)
	if pending != nil || !s.Focused("Tone") {
		t.Fatal("Enter in first field should move to the select without inserting")
	}
	saveNativeScreenshot(t, s, "panel-fields-select-focus-dark")
	s.Key(0, ui.KeySpace)
	saveNativeScreenshot(t, s, "panel-fields-select-menu-dark")
	s.Key(0, ui.KeyEscape)
	clickNative(t, s, "Next field")
	if pending != nil || !s.Focused("Notes") {
		t.Fatal("clicking Next field from the select should move to Notes")
	}
	if _, enter := s.Find("↵"); !enter || !s.HasText("⇧↵ New line") || s.HasText("Next field") {
		t.Fatal("the final multiline field should show Enter to insert and Shift+Enter for a newline")
	}
	saveNativeScreenshot(t, s, "panel-last-field-dark")
	s.Command("selectAll")
	s.Type("A line")
	s.Key(ui.Shift, ui.KeyEnter)
	s.Type("Another line")
	s.Key(0, ui.KeyEnter)
	if pending == nil || sent != "Mei / Direct / A line\nAnother line" {
		t.Fatalf("last field should insert all field values, got %q", sent)
	}
	s.Key(0, ui.KeyEnter)
	if _, ok := s.Find("Inserting…"); !ok || deliveries != 1 {
		t.Fatal("inserting should block duplicate Enter")
	}
	saveNativeScreenshot(t, s, "panel-inserting-dark")
	s.SetDark(false)
	saveNativeScreenshot(t, s, "panel-inserting-light")
	pending(errors.Join(errors.New("paste"), errAccessibility))
	s.Frame()
	if _, ok := s.Find("Open Settings"); !ok {
		t.Fatal("accessibility failure did not include the system settings action")
	}
	if p.insertion == nil || !s.Focused("Notes") {
		t.Fatal("failed insertion should return to the field being edited")
	}
	saveNativeScreenshot(t, s, "panel-failure-light")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "panel-failure-dark")
	clickNative(t, s, "Open Settings")
	if guideOpens != 1 {
		t.Fatal("the failed insertion action should open the Accessibility guide")
	}
	s.Key(ui.Cmd, ui.KeyEnter)
	if deliveries != 2 || sent != "Mei / Direct / A line\nAnother line" {
		t.Fatalf("retry did not preserve the filled variables: %q", sent)
	}
}

func TestNativeQuickPanelKeepsFieldsAfterPasteTargetChanges(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Greeting", "Hello {{input:Name}}", "plain")
	var submitted []string
	changed := errPasteTarget
	p := &quickPanel{vault: v, invalidate: func() {}, deliver: func(_ Phrase, text string, done func(error)) {
		submitted = append(submitted, text)
		if len(submitted) == 1 {
			done(changed)
		} else {
			done(nil)
		}
	}}
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Key(0, ui.KeyEnter)
	s.Type("Mei")
	s.Key(0, ui.KeyEnter)
	p.prepareToShow()
	s.Frame()
	if !s.Focused("Name") || !s.HasText(changed.Error()) {
		t.Fatal("reopening after a failed paste should show the error and return to the filled field")
	}
	saveNativeScreenshot(t, s, "panel-paste-target-changed")
	s.Key(0, ui.KeyEnter)
	if !slices.Equal(submitted, []string{"Hello Mei", "Hello Mei"}) {
		t.Fatalf("retry should insert the same filled snippet, got %q", submitted)
	}
}

func TestNativeQuickPanelRetriesSelectedSnippetAfterPasteFailure(t *testing.T) {
	v := testVault(t)
	addSnippet(t, v, "Alpha", "First snippet", "plain")
	addSnippet(t, v, "Zeta", "Selected snippet", "plain")
	old := readClipboardText
	t.Cleanup(func() { readClipboardText = old })
	readClipboardText = func() string { return "" }
	var submitted []string
	p := &quickPanel{vault: v, invalidate: func() {}, deliver: func(_ Phrase, text string, done func(error)) {
		submitted = append(submitted, text)
		done(errPasteTarget)
	}}
	p.prepareToShow()
	s := ui.NewTester(p.view, 760, 520)
	s.Key(0, ui.KeyDown)
	s.Key(0, ui.KeyEnter)
	p.prepareToShow()
	s.Frame()
	s.Key(0, ui.KeyEnter)
	if !slices.Equal(submitted, []string{"Selected snippet", "Selected snippet"}) {
		t.Fatalf("reopening should retry the selected snippet, got %q", submitted)
	}
}

func TestNativeManagerSettingsSidebarAndFooterPreference(t *testing.T) {
	v := testVault(t)
	m := &phraseManager{vault: v, group: "all"}
	m.reload()
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Settings")
	if _, ok := s.Find("All phrases"); !ok {
		t.Fatal("sidebar disappeared in settings")
	}
	saveNativeScreenshot(t, s, "manager-settings")
	clickNative(t, s, "Quick panel footer style")
	clickNative(t, s, "Keycaps")
	config, err := loadConfig(v.profile)
	if err != nil || config[panelFooterStyle] != "keycaps" {
		t.Fatalf("footer style did not persist: %v, %v", config[panelFooterStyle], err)
	}
	if _, ok := s.Find("External Skills"); !ok {
		t.Fatal("tools disappeared from the settings sidebar")
	}
	s.Scroll(500, 300, 0, 800)
	clickNative(t, s, "Documentation")
	if m.document != "help.md" {
		t.Fatal("could not open the documentation from the settings page")
	}
	saveNativeScreenshot(t, s, "manager-documentation")
	s.Key(0, ui.KeyEscape)
	if !m.settings || m.document != "" {
		t.Fatal("Esc should return from documentation to settings")
	}
	clickNative(t, s, "All phrases")
	if m.settings {
		t.Fatal("clicking a sidebar section did not leave Settings")
	}
}

func TestNativeQuickPanelCaretWidthPreference(t *testing.T) {
	v := testVault(t)
	m := &phraseManager{vault: v, group: "all"}
	m.reload()
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Settings")

	track, ok := s.Find("Quick panel search caret width")
	if !ok || !s.HasText("1 px") {
		t.Fatal("search caret slider should start at 1 px")
	}
	x, y := track.X+track.W/2, track.Y+track.H/2
	s.Press(track.X+10, y)
	s.Move(x, y)
	s.Release(x, y)
	if !s.HasText("2.5 px") {
		t.Fatal("dragging the slider to the middle should show 2.5 px")
	}
	config, err := loadConfig(v.profile)
	if err != nil || config["panelCaretWidth"] != 2.5 {
		t.Fatalf("search caret width did not persist: %v, %v", config["panelCaretWidth"], err)
	}
	saveNativeScreenshot(t, s, "manager-caret-width")

	v.config = config
	p := &quickPanel{vault: v}
	p.prepareToShow()
	saveNativeScreenshot(t, ui.NewTester(p.view, 760, 520), "panel-adjusted-caret")
}

func TestNativeQuickPanelPasteDelayPreference(t *testing.T) {
	v := testVault(t)
	m := &phraseManager{vault: v, group: "all"}
	m.reload()
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Settings")

	input, ok := s.Find("Delay before paste (ms)")
	if !ok || v.pasteDelayMS() != 0 {
		t.Fatal("paste delay should default to 0 ms")
	}
	s.ClickAt(input.X+20, input.Y+input.H/2)
	s.Command("selectAll")
	s.Type("25")
	if v.pasteDelayMS() != 25 {
		t.Fatalf("typing 25 should update the delay, got %g", v.pasteDelayMS())
	}
	config, err := loadConfig(v.profile)
	if err != nil {
		t.Fatal(err)
	}
	v.config = config
	if got := v.pasteDelayMS(); got != 25 {
		t.Fatalf("reopening settings should keep 25 ms, got %g", got)
	}
	s.Command("selectAll")
	s.Type("0")
	if v.pasteDelayMS() != 0 {
		t.Fatal("the optional delay must be able to return to 0 ms")
	}
	saveNativeScreenshot(t, s, "manager-paste-delay")
}

func TestNativeManagerTranslationStalenessAndAutosave(t *testing.T) {
	v := testVault(t)
	id := addSnippet(t, v, "Planning notes", "# Original\n\nReview the proposal.", "markdown")
	m := &phraseManager{vault: v, group: "all", sort: "Recently edited"}
	m.reload()
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Planning notes")
	if m.current == nil || m.current.ID != id {
		t.Fatalf("click did not open the phrase: %#v", m.current)
	}
	clickNative(t, s, "Add Chinese")
	clickNative(t, s, "Chinese translation")
	s.Type("# 中文\n\n审核提案。")
	s.Advance(time.Second)
	saved, err := v.store.Find("id", id)
	if err != nil || saved.Translation != "# 中文\n\n审核提案。" || saved.TranslationSource != "# Original\n\nReview the proposal." {
		t.Fatalf("autosave did not store the translation and its source: %#v, %v", saved, err)
	}
	clickNative(t, s, "Done")
	source, hasSource := s.Find("Original content")
	props, hasProps := s.Find("Properties")
	if !hasSource || !hasProps || props.X <= source.X || source.W < 190 {
		t.Fatalf("parallel editor and right-side properties do not fit: source=%v, properties=%v", source, props)
	}
	saveNativeScreenshot(t, s, "manager-parallel-minimum")
	clickNative(t, s, "Original content")
	s.Command("selectAll")
	s.Type("# Revised")
	s.Advance(time.Second)
	saved, err = v.store.Find("id", id)
	if err != nil || saved.ExpandedText != "# Revised" || saved.TranslationSource != "# Original\n\nReview the proposal." {
		t.Fatalf("editing source should make translation stale: %#v, %v", saved, err)
	}
	if _, ok := s.Find("Source changed · the Chinese translation may be out of date"); !ok {
		t.Fatal("manager did not expose the stale translation")
	}
	saveNativeScreenshot(t, s, "manager-parallel-stale")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "manager-parallel-dark")
	clickNative(t, s, "Update")
	if _, ok := s.Find("Chinese translation"); !ok {
		t.Fatal("Update did not open the Chinese translation editor")
	}
	clickNative(t, s, "Done")
	clickNative(t, s, "Chinese")
	settings, err := loadConfig(v.profile)
	if err != nil || settings["managerReadingMode"] != "chinese" {
		t.Fatalf("Chinese reading mode was not remembered: %v, %v", settings["managerReadingMode"], err)
	}
	reopened := &phraseManager{vault: &Vault{config: settings}}
	reopened.load(saved)
	if reopened.reading != 2 {
		t.Fatal("reopening a translated phrase did not restore Chinese reading mode")
	}
}

func TestNativeManagerPropertyAndSortControls(t *testing.T) {
	v := testVault(t)
	id := addSnippet(t, v, "Planning notes", "# Review the proposal", "markdown")
	m := &phraseManager{vault: v}
	m.open(id, "")
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Status")
	s.Key(0, ui.KeyDown)
	s.Key(0, ui.KeyEnter)
	s.Advance(time.Second)
	p, err := v.store.Find("id", id)
	if err != nil || p.Status != "iterating" {
		t.Fatalf("keyboard selection did not update the phrase status: %v, %v", p.Status, err)
	}
	clickNative(t, s, "Sort phrases")
	s.Key(0, ui.KeyEnd)
	s.Key(0, ui.KeyEnter)
	if m.sort != "Name A–Z" || m.current.ID != id {
		t.Fatal("changing sort order should keep the current phrase open")
	}
}

func TestNativeManagerSearchDuplicateAndDelete(t *testing.T) {
	v := testVault(t)
	id := addSnippet(t, v, "Planning notes", "Review the proposal.", "plain")
	m := &phraseManager{vault: v}
	m.open(nil, "")
	s := ui.NewTester(m.view, 1360, 860)
	saveNativeScreenshot(t, s, "manager-empty")
	clickNative(t, s, "Planning notes")
	saveNativeScreenshot(t, s, "manager-edit")
	s.SetDark(true)
	saveNativeScreenshot(t, s, "manager-edit-dark")
	source, ok := s.Find("Original content")
	if !ok {
		t.Fatal("missing editor")
	}
	s.ClickAt(source.X+90, source.Y+10)
	if !s.Focused("Original content") {
		t.Fatal("clicking the source line should focus the editor")
	}
	s.Key(ui.Cmd, ui.KeyD)
	if m.current.ID != id || len(m.data.Phrases) != 1 {
		t.Fatal("using the editor's Cmd+D should not duplicate a phrase")
	}
	s.Key(ui.Cmd, ui.KeyF)
	if s.Focused("Search phrases") {
		t.Fatal("Cmd+F in the editor should stay in the editor")
	}
	s.Key(0, ui.KeyEscape)
	clickNative(t, s, "Planning notes")
	s.Key(ui.Cmd, ui.KeyF)
	if !s.Focused("Search phrases") {
		t.Fatal("Cmd+F should focus the phrase search")
	}
	s.Type("not-a-match")
	if _, ok := s.Find("No matching phrases"); !ok {
		t.Fatal("no results should explain the empty list")
	}
	s.Command("selectAll")
	s.Type("Planning")
	clickNative(t, s, "Planning notes")
	s.Key(ui.Cmd, ui.KeyD)
	copy := m.current
	if copy == nil || copy.ID == id || copy.Phrase != "Copy of Planning notes" || copy.ExpandedText != "Review the proposal." {
		t.Fatalf("duplicate should select a separate copy: %#v", copy)
	}
	s.Key(ui.Cmd, ui.KeyBackspace)
	saveNativeScreenshot(t, s, "manager-delete")
	clickNative(t, s, "Delete")
	if _, err := v.store.Find("id", id); err != nil {
		t.Fatalf("deleting the duplicate affected the original: %v", err)
	}
	if len(m.data.Phrases) != 1 || m.current != nil {
		t.Fatal("deleting a phrase should remove it from the list and clear selection")
	}
}

func TestNativeManagerTools(t *testing.T) {
	v := testVault(t)
	id := addSnippet(t, v, "Planning notes", "Review the proposal.", "plain")
	if err := v.store.Increment(id); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "review")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: review\ndescription: Review a draft\n---\n\n# Review a draft\n\nRead the draft and summarize your feedback.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	v.config["skillDir"] = root
	m := &phraseManager{vault: v}
	m.open(nil, "")
	s := ui.NewTester(m.view, 1080, 600)
	clickNative(t, s, "Usage")
	if _, ok := s.Find("Times used 1  ·  Phrases used 1 / 1"); !ok {
		t.Fatal("usage page did not show the recorded insertion")
	}
	saveNativeScreenshot(t, s, "manager-usage")
	clickNative(t, s, "External Skills")
	clickNative(t, s, "/review")
	if _, ok := s.Find("Skill source"); !ok {
		t.Fatal("selecting a Skill did not open its source")
	}
	saveNativeScreenshot(t, s, "manager-skills")
	clickNative(t, s, "Enable /review")
	if !contains(configStrings(v.config["enabledSkills"]), "review") {
		t.Fatal("toggling a Skill did not enable it")
	}
}
