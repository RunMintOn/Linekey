package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

func managerTheme(c *ui.Context) *ui.Theme {
	theme := *c.Theme()
	if theme.Dark {
		theme.Background, theme.Surface = ui.Hex("#15141a"), ui.Hex("#211e27")
		theme.Text, theme.TextMuted = ui.Hex("#efece6"), ui.Hex("#9b958a")
		theme.SurfaceHover, theme.SurfacePressed = ui.Hex("#201f25"), ui.Hex("#2a2930")
		theme.Border, theme.Accent, theme.Danger = ui.Hex("#332f3a"), ui.Hex("#d05a43"), ui.Hex("#ed806b")
	} else {
		theme.Background, theme.Surface = ui.Hex("#f3efe4"), ui.Hex("#fffdf7")
		theme.Text, theme.TextMuted = ui.Hex("#23222a"), ui.Hex("#7d786f")
		theme.SurfaceHover, theme.SurfacePressed = ui.Hex("#ebe6da"), ui.Hex("#e4dfd3")
		theme.Border, theme.Accent, theme.Danger = ui.Hex("#e5dfd3"), ui.Hex("#b8432c"), ui.Hex("#b8432c")
	}
	theme.AccentHover, theme.AccentPressed, theme.Focus = theme.Accent, theme.Accent, theme.Accent
	theme.AccentText, theme.Selection = ui.Hex("#ffffff"), theme.Accent.Alpha(.23)
	theme.Radius, theme.FontSize = 6, 13
	c.SetTheme(&theme)
	c.Root().Background(theme.Background)
	return &theme
}

func managerNavigationTheme(c *ui.Context) func() {
	base := c.Theme()
	t := *base
	t.Accent, t.InactiveAccent, t.AccentText = t.SurfacePressed, t.SurfacePressed, t.Text
	t.Surface = t.Background
	c.SetTheme(&t)
	return func() { c.SetTheme(base) }
}

func managerSheet(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(t.Surface).
		Border(1, t.Border).Radius(9).Clip()
}

func managerAction(c *ui.Context, label string, color ui.Color, fn func()) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Padding(4, 7).Radius(5).Shrink(0)
	if b.Hovered() {
		b.Background(managerWell(t))
	}
	b.Children(func() { ui.Text(c, label).FontSize(11.5).TextColor(color).SingleLine() })
	if b.Clicked() {
		fn()
	}
	return b
}

func managerSection(c *ui.Context, label string) ui.Element {
	return smallText(c, label).FontSize(9).FontWeight(600).LetterSpacing(1)
}

func managerMetric(c *ui.Context, value int) ui.Element {
	return smallText(c, strconv.Itoa(value)).FontFeatures("tnum").TextAlign(ui.End).SingleLine()
}

func managerCode(c *ui.Context, state *editor.State, label string) ui.Element {
	t := c.Theme()
	colors := editor.DefaultTheme(t)
	colors.Background = t.Surface
	colors.LineNumber = t.TextMuted.Alpha(.55)
	colors.Tokens[editor.TokenHeading].Color = t.Text
	state.Theme = colors
	if state.Font.Size == 0 {
		state.Font = ui.Font{Family: "monospace", Size: 12.5}
	}
	state.LineHeight = 1.8
	state.NoActiveLine = !state.Focused()
	return editor.View(c, state).Label(label).FillWidth().Grow(1).MinWidth(0).MinHeight(0)
}

func managerWell(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(255, 255, 255, .058)
	}
	return ui.RGBA(35, 30, 20, .055)
}

func managerSearch(c *ui.Context, value *string, placeholder, label string) (input ui.Element) {
	t := c.Theme()
	ui.Row(c).Height(28).Padding(0, 9).Gap(6).FillWidth().AlignItems(ui.Center).
		Background(managerWell(t)).Radius(7).Children(func() {
		ui.Box(c).Size(11, 11).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.Circle(r.X+4.5, r.Y+4.5, 3)
			path.MoveTo(r.X+6.7, r.Y+6.7).LineTo(r.X+9.5, r.Y+9.5)
			p.StrokePath(&path, 1, t.TextMuted)
		})
		input = ui.TextInputBase(c, value).Label(label).Placeholder(placeholder).FontSize(11.5).
			Grow(1).MinWidth(0).Padding(0)
	})
	return input
}

func managerSelect(c *ui.Context, label, caption string, value *string, options []string, background ui.Color) ui.Element {
	t := c.Theme()
	sel := ui.SelectBase(c, value)
	trigger := sel.Trigger.Label(label).AlignItems(ui.Center).Gap(6).Height(26).Padding(0, 8).
		Background(background).Radius(6).MinWidth(0).Shrink(0)
	if trigger.Hovered() {
		trigger.Background(managerWell(t))
	}
	trigger.Children(func() {
		if caption != "" {
			smallText(c, caption).FontSize(10.5).Shrink(0)
			ui.Box(c).Grow(1).MinWidth(0)
		}
		ui.Text(c, *value).FontSize(11.5).MinWidth(0).SingleLine().Tooltip(*value)
		ui.Box(c).Size(7, 6).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+1, r.Y+2).LineTo(r.X+3.5, r.Y+4.5).LineTo(r.X+6, r.Y+2)
			p.StrokePath(&path, 1, t.TextMuted)
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Radius(7).Background(t.Surface).Border(1, t.Border).
			Shadow(0, 6, 20, 0, ui.RGB(0, 0, 0).Alpha(.18))
		ui.Scroll(c).MaxHeight(260).FillWidth().Children(func() {
			for _, option := range options {
				row := sel.Item(option).Padding(5, 8).Radius(5)
				if row.Highlighted() {
					row.Background(t.SurfacePressed)
				} else if option == *value {
					row.Background(managerWell(t))
				}
				row.Children(func() { ui.Text(c, option).FontSize(12).SingleLine() })
			}
		})
	})
	return trigger
}

func managerMarkdown(c *ui.Context, source string) {
	t := c.Theme()
	look := markdown.DefaultTheme(t)
	look.FontSize = 12.5
	look.LineHeight = 1.45
	look.BlockSpacing = .9
	sizes := [...]float32{1.12, 1.08, 1.04, 1, .95, .9}
	for i := range look.Headings {
		look.Headings[i].Size = sizes[i]
		look.Headings[i].Weight = 600
		look.Headings[i].Top = 1
		look.Headings[i].Bottom = .55
	}
	markdown.View(c, source, &markdown.Options{Theme: look}).FillWidth()
}

func quickPanelTheme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background, t.Surface, t.SurfaceHover = ui.Hex("#15141a"), ui.Hex("#1c1a21"), ui.Hex("#26232b")
		t.Text, t.TextMuted, t.Accent = ui.Hex("#efece6"), ui.Hex("#9b958a"), ui.Hex("#e77760")
		t.AccentText, t.Danger = t.Background, ui.Hex("#ef9380")
		t.Border = ui.Hex("#ffffff").Alpha(.07)
	} else {
		t.Background, t.Surface, t.SurfaceHover = ui.Hex("#f6f3ea"), ui.Hex("#fdfbf6"), ui.Hex("#ffffff")
		t.Text, t.TextMuted, t.Accent = ui.Hex("#23222a"), ui.Hex("#68645c"), ui.Hex("#a93c28")
		t.AccentText, t.Danger = ui.Hex("#ffffff"), t.Accent
		t.Border = ui.Hex("#231e14").Alpha(.09)
	}
	t.AccentHover, t.AccentPressed = t.Accent, t.Accent
	t.Focus = t.Accent
	t.Selection, t.InactiveAccent = t.Accent.Alpha(.24), t.Accent
	t.Radius = 9
	c.SetTheme(&t)
	c.Root().Background(t.Background)
	return &t
}

func nativeButton(c *ui.Context, text string, action func()) {
	if ui.Button(c, text).Clicked() {
		action()
	}
}

func smallText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(12).TextColor(c.Theme().TextMuted)
}

func nativeReading(c *ui.Context, source string) {
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Padding(6, 18, 12).Children(func() {
			managerMarkdown(c, source)
		})
	})
}

func previewLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	for i := range s {
		if i >= 420 {
			return s[:i]
		}
	}
	return s
}
