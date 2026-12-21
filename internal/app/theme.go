// Package app wires MarkText's MyGo native GPU UI, OS menus, dialogs, and
// keyboard shortcuts onto the pure-Go document and workspace domains.
package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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
	themed.Surface = toUIColor(p.FloatBg)
	themed.SurfaceHover = toUIColor(p.SidebarHover)
	themed.SurfacePressed = toUIColor(p.AccentSoft)
	themed.Border = toUIColor(p.Border)
	themed.Text = toUIColor(p.EditorFg)
	themed.TextMuted = toUIColor(p.EditorMuted)
	themed.Accent = toUIColor(p.Accent)
	themed.AccentHover = toUIColor(p.AccentHover)
	themed.AccentPressed = toUIColor(p.AccentHover)
	themed.Selection = toUIColor(p.Selection)
	themed.Focus = toUIColor(p.Accent.WithAlpha(160))
	themed.Danger = toUIColor(p.Danger)
	themed.Success = toUIColor(p.Success)
	themed.Scrollbar = toUIColor(p.Scrollbar)
	themed.ScrollbarWidth = 8
	themed.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 10,
		ThumbWidth: 6,
		Radius:     3,
		MinLength:  28,
		Thumb:      toUIColor(p.Scrollbar),
		Hover:      toUIColor(p.ScrollbarHov),
		Active:     toUIColor(p.ScrollbarHov),
	}
	themed.Radius = 5
	themed.Spacing = 4
	return &themed
}

func buildRichTextTheme(p theme.Palette, prefs config.Preferences, padX, padY float32) *richtext.Theme {
	// Heading scale ratios match upstream Muya blockSyntax.css.
	scales := [6]float32{1.875, 1.5, 1.375, 1.25, 1.125, 1.0}
	topSpaces := [6]float32{0.8, 0.72, 0.65, 0.58, 0.52, 0.48}
	var headings [6]richtext.HeadingStyle
	for i, sz := range scales {
		headings[i] = richtext.HeadingStyle{
			Size:       sz,
			Weight:     700,
			Color:      toUIColor(p.HeadingColors[i]),
			Top:        topSpaces[i],
			Bottom:     0.32,
			LineHeight: 1.4,
		}
	}
	codeRatio := float32(prefs.CodeFontSize) / float32(max(11, prefs.FontSize))
	return &richtext.Theme{
		Text:                  toUIColor(p.EditorFg),
		Muted:                 toUIColor(p.EditorMuted),
		Link:                  toUIColor(p.Link),
		Caret:                 toUIColor(p.Accent),
		Selection:             toUIColor(p.Selection),
		CodeSize:              codeRatio,
		Code:                  toUIColor(p.CodeFg),
		CodeBackground:        toUIColor(p.CodeBg),
		CodeBlockBackground:   toUIColor(p.CodeBlockBg),
		CodeBlockRadius:       0.32,
		CodeBlockPadding:      [2]float32{0.95, 0.78},
		TableHeaderWeight:     700,
		TableBorder:           toUIColor(p.TableBorder),
		TableHeaderBackground: toUIColor(p.TableHeaderBg),
		TableCellPadding:      [2]float32{0.85, 0.5},
		TableSpacing:          0.75,
		Headings:              headings,
		ParagraphSpacing:      0.62,
		Indent:                1.7,
		Marker:                toUIColor(p.Accent),
		Checkbox:              toUIColor(p.Accent),
		Checkmark:             ui.RGB(255, 255, 255),
		QuoteBar:              toUIColor(p.QuoteBorder),
		QuoteText:             toUIColor(p.QuoteFg),
		QuoteBarWidth:         2.5,
		Padding:               [2]float32{padX, padY},
	}
}

func buildMarkdownViewTheme(p theme.Palette, prefs config.Preferences) *markdown.Theme {
	codeRatio := float32(prefs.CodeFontSize) / float32(max(11, prefs.FontSize))
	scales := [6]float32{1.875, 1.5, 1.375, 1.25, 1.125, 1.0}
	var headings [6]markdown.HeadingStyle
	for i, sz := range scales {
		headings[i] = markdown.HeadingStyle{
			Size:   sz,
			Weight: 700,
			Color:  toUIColor(p.HeadingColors[i]),
			Top:    1.0,
			Bottom: 0.45,
		}
	}
	return &markdown.Theme{
		FontSize:            float32(prefs.FontSize),
		LineHeight:          float32(prefs.LineHeight),
		CodeLineHeight:      1.55,
		Text:                toUIColor(p.EditorFg),
		Muted:               toUIColor(p.EditorMuted),
		Link:                toUIColor(p.Link),
		Strong:              toUIColor(p.Heading),
		StrongWeight:        700,
		Code:                toUIColor(p.CodeFg),
		CodeBackground:      toUIColor(p.CodeBg),
		CodeSize:            codeRatio,
		InlineCodeSize:      codeRatio,
		BlockSpacing:        0.78,
		ItemSpacing:         0.28,
		Headings:            headings,
		QuoteBar:            toUIColor(p.QuoteBorder),
		QuoteText:           toUIColor(p.QuoteFg),
		QuoteBarWidth:       2.5,
		Rule:                toUIColor(p.Border),
		CodeBlockBackground: toUIColor(p.CodeBlockBg),
		CodeBlockBorder:     toUIColor(p.TableBorder),
		CodeBlockRadius:     5,
		CodeBlockPadding:    0.95,
		CodeColors:          buildSourceEditorTheme(p),
		TableBorder:         toUIColor(p.TableBorder),
		TableHeader:         toUIColor(p.TableHeaderBg),
		TableCellPadding:    [2]float32{0.85, 0.5},
		Checkbox:            toUIColor(p.Accent),
	}
}

func buildSourceEditorTheme(p theme.Palette) *editor.Theme {
	activeLine := ui.RGBA(0, 0, 0, 0.03)
	if p.IsDark {
		activeLine = ui.RGBA(255, 255, 255, 0.04)
	}
	et := &editor.Theme{
		Background:        toUIColor(p.EditorBg),
		Text:              toUIColor(p.EditorFg),
		LineNumber:        toUIColor(p.EditorMuted.WithAlpha(165)),
		ActiveLineNumber:  toUIColor(p.EditorFg),
		ActiveLine:        activeLine,
		Selection:         toUIColor(p.Selection),
		InactiveSelection: toUIColor(p.Selection.WithAlpha(110)),
		Cursor:            toUIColor(p.Accent),
		IndentGuide:       toUIColor(p.Border.WithAlpha(120)),
		ActiveIndentGuide: toUIColor(p.EditorMuted.WithAlpha(160)),
	}
	et.Tokens[editor.TokenKeyword] = editor.TokenStyle{Color: toUIColor(p.SyntaxKeyword)}
	et.Tokens[editor.TokenOperator] = editor.TokenStyle{Color: toUIColor(p.SyntaxKeyword)}
	et.Tokens[editor.TokenType] = editor.TokenStyle{Color: toUIColor(p.SyntaxFunc)}
	et.Tokens[editor.TokenFunction] = editor.TokenStyle{Color: toUIColor(p.SyntaxFunc)}
	et.Tokens[editor.TokenString] = editor.TokenStyle{Color: toUIColor(p.SyntaxString)}
	et.Tokens[editor.TokenNumber] = editor.TokenStyle{Color: toUIColor(p.SyntaxNumber)}
	et.Tokens[editor.TokenConstant] = editor.TokenStyle{Color: toUIColor(p.SyntaxNumber)}
	et.Tokens[editor.TokenComment] = editor.TokenStyle{Color: toUIColor(p.SyntaxComment), Italic: true}
	et.Tokens[editor.TokenHeading] = editor.TokenStyle{Color: toUIColor(p.HeadingColors[0]), Bold: true}
	et.Tokens[editor.TokenLink] = editor.TokenStyle{Color: toUIColor(p.Link)}
	et.Tokens[editor.TokenCode] = editor.TokenStyle{Color: toUIColor(p.CodeFg)}
	et.Tokens[editor.TokenStrong] = editor.TokenStyle{Color: toUIColor(p.Heading), Bold: true}
	et.Tokens[editor.TokenEmphasis] = editor.TokenStyle{Color: toUIColor(p.EditorFg), Italic: true}
	return et
}
