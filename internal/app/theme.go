// Package app wires MarkText's MyGo native GPU UI, OS menus, dialogs, and
// keyboard shortcuts onto the pure-Go document and workspace domains.
package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/theme"
)

func toUIColor(c theme.RGBA) ui.Color {
	if c.A == 0xFF {
		return ui.RGB(c.R, c.G, c.B)
	}
	return ui.RGBA(c.R, c.G, c.B, float32(c.A)/255.0)
}

func buildWindowTheme(p theme.Palette) *ui.Theme {
	var base *ui.Theme
	if p.IsDark {
		base = ui.DarkTheme()
	} else {
		base = ui.LightTheme()
	}
	themed := *base.WithAccent(toUIColor(p.Accent))
	themed.Dark = p.IsDark
	themed.Background = toUIColor(p.EditorBg)
	themed.Surface = toUIColor(p.SidebarBg)
	themed.SurfaceHover = toUIColor(p.SidebarActive)
	themed.SurfacePressed = toUIColor(p.AccentSoft)
	themed.Border = toUIColor(p.Border)
	themed.Text = toUIColor(p.EditorFg)
	themed.TextMuted = toUIColor(p.EditorMuted)
	themed.Danger = toUIColor(p.Danger)
	themed.Success = toUIColor(p.Success)
	themed.Radius = 6
	themed.Spacing = 4
	return &themed
}

func buildRichTextTheme(p theme.Palette) *richtext.Theme {
	headingColor := toUIColor(p.Heading)
	scales := [6]float32{2.0, 1.6, 1.35, 1.18, 1.06, 1.0}
	var headings [6]richtext.HeadingStyle
	for i, sz := range scales {
		headings[i] = richtext.HeadingStyle{
			Size:   sz,
			Weight: 700,
			Color:  headingColor,
			Top:    0.65,
			Bottom: 0.3,
		}
	}
	return &richtext.Theme{
		Text:                  toUIColor(p.EditorFg),
		Muted:                 toUIColor(p.EditorMuted),
		Link:                  toUIColor(p.Link),
		Caret:                 toUIColor(p.Accent),
		Code:                  toUIColor(p.CodeFg),
		CodeBackground:        toUIColor(p.CodeBg),
		CodeBlockBackground:   toUIColor(p.CodeBg),
		TableBorder:           toUIColor(p.Border),
		TableHeaderBackground: toUIColor(p.SidebarBg),
		Headings:              headings,
		ParagraphSpacing:      0.55,
		Marker:                toUIColor(p.Accent),
		Checkbox:              toUIColor(p.Accent),
		QuoteBar:              toUIColor(p.QuoteBorder),
		QuoteText:             toUIColor(p.QuoteFg),
	}
}

func buildMarkdownViewTheme(p theme.Palette, prefs config.Preferences) *markdown.Theme {
	codeRatio := float32(prefs.CodeFontSize) / float32(max(11, prefs.FontSize))
	return &markdown.Theme{
		FontSize:            float32(prefs.FontSize),
		LineHeight:          float32(prefs.LineHeight),
		Text:                toUIColor(p.EditorFg),
		Muted:               toUIColor(p.EditorMuted),
		Link:                toUIColor(p.Link),
		Strong:              toUIColor(p.Heading),
		Code:                toUIColor(p.CodeFg),
		CodeBackground:      toUIColor(p.CodeBg),
		CodeSize:            codeRatio,
		InlineCodeSize:      codeRatio,
		QuoteBar:            toUIColor(p.QuoteBorder),
		QuoteText:           toUIColor(p.QuoteFg),
		Rule:                toUIColor(p.Border),
		CodeBlockBackground: toUIColor(p.CodeBg),
		CodeBlockBorder:     toUIColor(p.Border),
		TableBorder:         toUIColor(p.Border),
		TableHeader:         toUIColor(p.SidebarBg),
		Checkbox:            toUIColor(p.Accent),
	}
}
