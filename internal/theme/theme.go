// Package theme defines MarkText's built-in color palettes for light and dark
// modes aligned with upstream MarkText's authentic theme stylesheets.
package theme

import "github.com/marktext/marktext/internal/i18n"

// RGBA stores an 8-bit sRGB color with alpha so UI layers can convert to any
// native color type without parsing hex strings at render time.
type RGBA struct {
	R, G, B, A uint8
}

// Hex converts a 24-bit 0xRRGGBB literal into an opaque RGBA value.
func Hex(rgb uint32) RGBA {
	return RGBA{
		R: uint8((rgb >> 16) & 0xFF),
		G: uint8((rgb >> 8) & 0xFF),
		B: uint8(rgb & 0xFF),
		A: 0xFF,
	}
}

// WithAlpha returns a copy of c with alpha scaled to a.
func (c RGBA) WithAlpha(a uint8) RGBA {
	c.A = a
	return c
}

// Palette holds semantic surface, text, border, floating panel, and syntax
// accent colors for one MarkText theme.
type Palette struct {
	ID            string
	NameZhCN      string
	NameEn        string
	IsDark        bool
	Accent        RGBA
	AccentHover   RGBA
	AccentSoft    RGBA
	EditorBg      RGBA
	EditorFg      RGBA
	EditorMuted   RGBA
	SidebarBg     RGBA
	SidebarFg     RGBA
	SidebarHover  RGBA
	SidebarActive RGBA
	SidebarBorder RGBA
	Icon          RGBA
	IconActive    RGBA
	ToolbarBg     RGBA
	TabBarBg      RGBA
	TabActiveBg   RGBA
	StatusBarBg   RGBA
	Border        RGBA
	FloatBg       RGBA
	FloatBorder   RGBA
	FloatHover    RGBA
	FloatShadow   RGBA
	CodeBg        RGBA
	CodeFg        RGBA
	CodeBlockBg   RGBA
	CodeBlockFg   RGBA
	TableBorder   RGBA
	TableHeaderBg RGBA
	Heading       RGBA
	HeadingColors [6]RGBA
	QuoteBorder   RGBA
	QuoteFg       RGBA
	Link          RGBA
	Selection     RGBA
	Scrollbar     RGBA
	ScrollbarHov  RGBA
	Danger        RGBA
	Success       RGBA
	ModalScrim    RGBA
	InputBg       RGBA
	SyntaxKeyword RGBA
	SyntaxString  RGBA
	SyntaxFunc    RGBA
	SyntaxNumber  RGBA
	SyntaxComment RGBA
}

// DisplayName returns the localized name of the palette for the active locale.
func (p Palette) DisplayName() string {
	if i18n.CurrentLocale() == i18n.LocaleEn {
		return p.NameEn
	}
	return p.NameZhCN
}

func uniformHeadings(c RGBA) [6]RGBA {
	return [6]RGBA{c, c, c, c, c, c}
}

var builtinPalettes = []Palette{
	{
		ID:            "cadmium-light",
		NameZhCN:      "Cadmium 浅色",
		NameEn:        "Cadmium Light",
		IsDark:        false,
		Accent:        Hex(0x21B56F),
		AccentHover:   Hex(0x1C9F60),
		AccentSoft:    Hex(0x21B56F).WithAlpha(34),
		EditorBg:      Hex(0xFFFFFF),
		EditorFg:      Hex(0x4D4D4D),
		EditorMuted:   Hex(0x888E96),
		SidebarBg:     Hex(0xF2F2F2),
		SidebarFg:     Hex(0x4D4D4D),
		SidebarHover:  Hex(0x000000).WithAlpha(10),
		SidebarActive: Hex(0x21B56F).WithAlpha(24),
		SidebarBorder: Hex(0xE4E6E8),
		Icon:          Hex(0x6B737B),
		IconActive:    Hex(0x21B56F),
		ToolbarBg:     Hex(0xF8F9FA),
		TabBarBg:      Hex(0xF2F2F2),
		TabActiveBg:   Hex(0xFFFFFF),
		StatusBarBg:   Hex(0xF5F6F7),
		Border:        Hex(0xE6E6E6),
		FloatBg:       Hex(0xFFFFFF),
		FloatBorder:   Hex(0x000000).WithAlpha(26),
		FloatHover:    Hex(0x000000).WithAlpha(12),
		FloatShadow:   Hex(0x0F0F0F).WithAlpha(32),
		CodeBg:        Hex(0xD8D8D8).WithAlpha(110),
		CodeFg:        Hex(0x3D434A),
		CodeBlockBg:   Hex(0xF7F7F8),
		CodeBlockFg:   Hex(0x383A42),
		TableBorder:   Hex(0xE5E5E5),
		TableHeaderBg: Hex(0xF6F7F8),
		Heading:       Hex(0x333333),
		HeadingColors: uniformHeadings(Hex(0x333333)),
		QuoteBorder:   Hex(0x21B56F),
		QuoteFg:       Hex(0x767E87),
		Link:          Hex(0x21B56F),
		Selection:     Hex(0x21B56F).WithAlpha(52),
		Scrollbar:     Hex(0x000000).WithAlpha(52),
		ScrollbarHov:  Hex(0x000000).WithAlpha(98),
		Danger:        Hex(0xE5534B),
		Success:       Hex(0x21B56F),
		ModalScrim:    Hex(0x10161F).WithAlpha(100),
		InputBg:       Hex(0x000000).WithAlpha(13),
		SyntaxKeyword: Hex(0xA626A4),
		SyntaxString:  Hex(0x50A14F),
		SyntaxFunc:    Hex(0x4078F2),
		SyntaxNumber:  Hex(0x986801),
		SyntaxComment: Hex(0xA0A1A7),
	},
	{
		ID:            "material-dark",
		NameZhCN:      "Material 深色",
		NameEn:        "Material Dark",
		IsDark:        true,
		Accent:        Hex(0xF48237),
		AccentHover:   Hex(0xF5914F),
		AccentSoft:    Hex(0xF48237).WithAlpha(42),
		EditorBg:      Hex(0x34393F),
		EditorFg:      Hex(0xC2C8D1),
		EditorMuted:   Hex(0x838C98),
		SidebarBg:     Hex(0x272D34),
		SidebarFg:     Hex(0xA8B0BC),
		SidebarHover:  Hex(0xFFFFFF).WithAlpha(10),
		SidebarActive: Hex(0xF48237).WithAlpha(30),
		SidebarBorder: Hex(0x3D454E),
		Icon:          Hex(0x8E97A3),
		IconActive:    Hex(0xF48237),
		ToolbarBg:     Hex(0x2F353C),
		TabBarBg:      Hex(0x2C3138),
		TabActiveBg:   Hex(0x34393F),
		StatusBarBg:   Hex(0x272D34),
		Border:        Hex(0x47505A),
		FloatBg:       Hex(0x3C4650),
		FloatBorder:   Hex(0x505B67),
		FloatHover:    Hex(0xFFFFFF).WithAlpha(18),
		FloatShadow:   Hex(0x000000).WithAlpha(92),
		CodeBg:        Hex(0x474E56),
		CodeFg:        Hex(0xD3DAE4),
		CodeBlockBg:   Hex(0x3D434B),
		CodeBlockFg:   Hex(0xE4E8EE),
		TableBorder:   Hex(0x525B65),
		TableHeaderBg: Hex(0x3D434B),
		Heading:       Hex(0xCDD4DF),
		HeadingColors: uniformHeadings(Hex(0xCDD4DF)),
		QuoteBorder:   Hex(0xF48237),
		QuoteFg:       Hex(0x969FA9),
		Link:          Hex(0xE88649),
		Selection:     Hex(0xFFFFFF).WithAlpha(46),
		Scrollbar:     Hex(0xFFFFFF).WithAlpha(58),
		ScrollbarHov:  Hex(0xFFFFFF).WithAlpha(104),
		Danger:        Hex(0xFF6969),
		Success:       Hex(0x98C379),
		ModalScrim:    Hex(0x0A0D10).WithAlpha(155),
		InputBg:       Hex(0x1E2329),
		SyntaxKeyword: Hex(0x61AFEF),
		SyntaxString:  Hex(0x98C379),
		SyntaxFunc:    Hex(0xE5C07B),
		SyntaxNumber:  Hex(0xD19A66),
		SyntaxComment: Hex(0x7F848E),
	},
	{
		ID:            "dark",
		NameZhCN:      "Cadmium 深色",
		NameEn:        "Cadmium Dark",
		IsDark:        true,
		Accent:        Hex(0x409EFF),
		AccentHover:   Hex(0x5AABFF),
		AccentSoft:    Hex(0x409EFF).WithAlpha(42),
		EditorBg:      Hex(0x282828),
		EditorFg:      Hex(0xD4D4D4),
		EditorMuted:   Hex(0x888C91),
		SidebarBg:     Hex(0x232323),
		SidebarFg:     Hex(0xB8B8B8),
		SidebarHover:  Hex(0xFFFFFF).WithAlpha(10),
		SidebarActive: Hex(0x409EFF).WithAlpha(34),
		SidebarBorder: Hex(0x353535),
		Icon:          Hex(0x9A9A9A),
		IconActive:    Hex(0x409EFF),
		ToolbarBg:     Hex(0x252525),
		TabBarBg:      Hex(0x212121),
		TabActiveBg:   Hex(0x282828),
		StatusBarBg:   Hex(0x222222),
		Border:        Hex(0x3B3C3E),
		FloatBg:       Hex(0x3A3B3D),
		FloatBorder:   Hex(0x4C4D50),
		FloatHover:    Hex(0xFFFFFF).WithAlpha(16),
		FloatShadow:   Hex(0x000000).WithAlpha(95),
		CodeBg:        Hex(0x3E3F41),
		CodeFg:        Hex(0xECECE8),
		CodeBlockBg:   Hex(0x333436),
		CodeBlockFg:   Hex(0xF8F8F2),
		TableBorder:   Hex(0x404244),
		TableHeaderBg: Hex(0x323335),
		Heading:       Hex(0xE6E6E6),
		HeadingColors: uniformHeadings(Hex(0xE6E6E6)),
		QuoteBorder:   Hex(0x409EFF),
		QuoteFg:       Hex(0x9A9FA6),
		Link:          Hex(0x409EFF),
		Selection:     Hex(0x66B1FF).WithAlpha(68),
		Scrollbar:     Hex(0xFFFFFF).WithAlpha(56),
		ScrollbarHov:  Hex(0xFFFFFF).WithAlpha(102),
		Danger:        Hex(0xF56C6C),
		Success:       Hex(0x67C23A),
		ModalScrim:    Hex(0x000000).WithAlpha(160),
		InputBg:       Hex(0x2F3336),
		SyntaxKeyword: Hex(0x66B1FF),
		SyntaxString:  Hex(0x98C379),
		SyntaxFunc:    Hex(0xE5C07B),
		SyntaxNumber:  Hex(0xD19A66),
		SyntaxComment: Hex(0x7E8287),
	},
	{
		ID:            "graphite",
		NameZhCN:      "Graphite 浅色",
		NameEn:        "Graphite Light",
		IsDark:        false,
		Accent:        Hex(0x6886AA),
		AccentHover:   Hex(0x567396),
		AccentSoft:    Hex(0x6886AA).WithAlpha(32),
		EditorBg:      Hex(0xF7F7F7),
		EditorFg:      Hex(0x2B3032),
		EditorMuted:   Hex(0x7A8288),
		SidebarBg:     Hex(0xECECEC),
		SidebarFg:     Hex(0x3B4043),
		SidebarHover:  Hex(0x000000).WithAlpha(10),
		SidebarActive: Hex(0x6886AA).WithAlpha(28),
		SidebarBorder: Hex(0xDDDDDF),
		Icon:          Hex(0x6D747A),
		IconActive:    Hex(0x6886AA),
		ToolbarBg:     Hex(0xF2F2F2),
		TabBarBg:      Hex(0xEAEAEA),
		TabActiveBg:   Hex(0xF7F7F7),
		StatusBarBg:   Hex(0xECECEC),
		Border:        Hex(0xDADDE1),
		FloatBg:       Hex(0xFFFFFF),
		FloatBorder:   Hex(0x000000).WithAlpha(24),
		FloatHover:    Hex(0x000000).WithAlpha(12),
		FloatShadow:   Hex(0x0F0F0F).WithAlpha(30),
		CodeBg:        Hex(0xE6E8EB),
		CodeFg:        Hex(0x3E4448),
		CodeBlockBg:   Hex(0xEFEFEF),
		CodeBlockFg:   Hex(0x363B3E),
		TableBorder:   Hex(0xD8DCE0),
		TableHeaderBg: Hex(0xEEEEEE),
		Heading:       Hex(0x364A62),
		HeadingColors: uniformHeadings(Hex(0x364A62)),
		QuoteBorder:   Hex(0x6886AA),
		QuoteFg:       Hex(0x677077),
		Link:          Hex(0x5276A0),
		Selection:     Hex(0x6886AA).WithAlpha(55),
		Scrollbar:     Hex(0x000000).WithAlpha(48),
		ScrollbarHov:  Hex(0x000000).WithAlpha(92),
		Danger:        Hex(0xD9534F),
		Success:       Hex(0x4B9E6D),
		ModalScrim:    Hex(0x1A1E22).WithAlpha(110),
		InputBg:       Hex(0xE6E7E9),
		SyntaxKeyword: Hex(0x567396),
		SyntaxString:  Hex(0x467E56),
		SyntaxFunc:    Hex(0x42628A),
		SyntaxNumber:  Hex(0x8C5D32),
		SyntaxComment: Hex(0x8B939A),
	},
	{
		ID:            "ulysses",
		NameZhCN:      "Ulysses 浅色",
		NameEn:        "Ulysses Light",
		IsDark:        false,
		Accent:        Hex(0x0C8BBA),
		AccentHover:   Hex(0x09759E),
		AccentSoft:    Hex(0x0C8BBA).WithAlpha(30),
		EditorBg:      Hex(0xF3F3F3),
		EditorFg:      Hex(0x3C3C3C),
		EditorMuted:   Hex(0x7E7E7E),
		SidebarBg:     Hex(0xEAEAEA),
		SidebarFg:     Hex(0x4A4A4A),
		SidebarHover:  Hex(0x000000).WithAlpha(10),
		SidebarActive: Hex(0x0C8BBA).WithAlpha(28),
		SidebarBorder: Hex(0xDCDCDC),
		Icon:          Hex(0x6E6E6E),
		IconActive:    Hex(0x0C8BBA),
		ToolbarBg:     Hex(0xEFEFEF),
		TabBarBg:      Hex(0xE6E6E6),
		TabActiveBg:   Hex(0xF3F3F3),
		StatusBarBg:   Hex(0xEAEAEA),
		Border:        Hex(0xD8D8D8),
		FloatBg:       Hex(0xFAFAFA),
		FloatBorder:   Hex(0x000000).WithAlpha(24),
		FloatHover:    Hex(0x000000).WithAlpha(12),
		FloatShadow:   Hex(0x0F0F0F).WithAlpha(30),
		CodeBg:        Hex(0xE4E7EA),
		CodeFg:        Hex(0x0A6F94),
		CodeBlockBg:   Hex(0xEAECEF),
		CodeBlockFg:   Hex(0x363636),
		TableBorder:   Hex(0xD6D6D6),
		TableHeaderBg: Hex(0xE9E9E9),
		Heading:       Hex(0x0C8BBA),
		HeadingColors: uniformHeadings(Hex(0x0C8BBA)),
		QuoteBorder:   Hex(0x0C8BBA),
		QuoteFg:       Hex(0x6E6E6E),
		Link:          Hex(0x0C8BBA),
		Selection:     Hex(0x0C8BBA).WithAlpha(50),
		Scrollbar:     Hex(0x000000).WithAlpha(48),
		ScrollbarHov:  Hex(0x000000).WithAlpha(92),
		Danger:        Hex(0xE05A5A),
		Success:       Hex(0x1A9F7F),
		ModalScrim:    Hex(0x181C20).WithAlpha(110),
		InputBg:       Hex(0xE4E4E4),
		SyntaxKeyword: Hex(0x09759E),
		SyntaxString:  Hex(0x2F855A),
		SyntaxFunc:    Hex(0x0C8BBA),
		SyntaxNumber:  Hex(0xB7791F),
		SyntaxComment: Hex(0x8C8C8C),
	},
	{
		ID:            "one-dark",
		NameZhCN:      "One Dark",
		NameEn:        "One Dark",
		IsDark:        true,
		Accent:        Hex(0x568AF2),
		AccentHover:   Hex(0x6C9BF4),
		AccentSoft:    Hex(0x568AF2).WithAlpha(42),
		EditorBg:      Hex(0x282C34),
		EditorFg:      Hex(0xABB2BF),
		EditorMuted:   Hex(0x6B727D),
		SidebarBg:     Hex(0x21252B),
		SidebarFg:     Hex(0x9DA5B4),
		SidebarHover:  Hex(0xFFFFFF).WithAlpha(10),
		SidebarActive: Hex(0x568AF2).WithAlpha(34),
		SidebarBorder: Hex(0x181A1F),
		Icon:          Hex(0x8891A0),
		IconActive:    Hex(0x568AF2),
		ToolbarBg:     Hex(0x242830),
		TabBarBg:      Hex(0x21252B),
		TabActiveBg:   Hex(0x282C34),
		StatusBarBg:   Hex(0x21252B),
		Border:        Hex(0x363B44),
		FloatBg:       Hex(0x323842),
		FloatBorder:   Hex(0x454D5A),
		FloatHover:    Hex(0xFFFFFF).WithAlpha(16),
		FloatShadow:   Hex(0x000000).WithAlpha(98),
		CodeBg:        Hex(0x353B45),
		CodeFg:        Hex(0xE5C07B),
		CodeBlockBg:   Hex(0x2F343E),
		CodeBlockFg:   Hex(0xABB2BF),
		TableBorder:   Hex(0x3C424D),
		TableHeaderBg: Hex(0x2E333C),
		Heading:       Hex(0xD7DAE0),
		HeadingColors: [6]RGBA{
			Hex(0xE06C75),
			Hex(0x61AFEF),
			Hex(0xC678DD),
			Hex(0x98C379),
			Hex(0xE5C07B),
			Hex(0x56B6C2),
		},
		QuoteBorder:   Hex(0xE2C08D),
		QuoteFg:       Hex(0x848B98),
		Link:          Hex(0x61AFEF),
		Selection:     Hex(0x568AF2).WithAlpha(70),
		Scrollbar:     Hex(0xFFFFFF).WithAlpha(52),
		ScrollbarHov:  Hex(0xFFFFFF).WithAlpha(96),
		Danger:        Hex(0xE06C75),
		Success:       Hex(0x98C379),
		ModalScrim:    Hex(0x090B0E).WithAlpha(165),
		InputBg:       Hex(0x1D2026),
		SyntaxKeyword: Hex(0xC678DD),
		SyntaxString:  Hex(0x98C379),
		SyntaxFunc:    Hex(0x61AFEF),
		SyntaxNumber:  Hex(0xD19A66),
		SyntaxComment: Hex(0x5C6370),
	},
	{
		ID:            "tokyo-night",
		NameZhCN:      "Tokyo Night",
		NameEn:        "Tokyo Night",
		IsDark:        true,
		Accent:        Hex(0x7AA2F7),
		AccentHover:   Hex(0x89B4FA),
		AccentSoft:    Hex(0x7AA2F7).WithAlpha(42),
		EditorBg:      Hex(0x1A1B26),
		EditorFg:      Hex(0xC0CAF5),
		EditorMuted:   Hex(0x667099),
		SidebarBg:     Hex(0x16161E),
		SidebarFg:     Hex(0xA9B1D6),
		SidebarHover:  Hex(0xC0CAF5).WithAlpha(12),
		SidebarActive: Hex(0x7AA2F7).WithAlpha(36),
		SidebarBorder: Hex(0x101016),
		Icon:          Hex(0x7A84A8),
		IconActive:    Hex(0x7AA2F7),
		ToolbarBg:     Hex(0x181924),
		TabBarBg:      Hex(0x16161E),
		TabActiveBg:   Hex(0x1A1B26),
		StatusBarBg:   Hex(0x16161E),
		Border:        Hex(0x292E42),
		FloatBg:       Hex(0x24283B),
		FloatBorder:   Hex(0x363D59),
		FloatHover:    Hex(0xC0CAF5).WithAlpha(16),
		FloatShadow:   Hex(0x000000).WithAlpha(110),
		CodeBg:        Hex(0x24283B),
		CodeFg:        Hex(0x7DCFFF),
		CodeBlockBg:   Hex(0x1F2335),
		CodeBlockFg:   Hex(0xC0CAF5),
		TableBorder:   Hex(0x2C324A),
		TableHeaderBg: Hex(0x202436),
		Heading:       Hex(0xC0CAF5),
		HeadingColors: [6]RGBA{
			Hex(0xBB9AF7),
			Hex(0x7AA2F7),
			Hex(0x7DCFFF),
			Hex(0x9ECE6A),
			Hex(0xE0AF68),
			Hex(0xF7768E),
		},
		QuoteBorder:   Hex(0x414868),
		QuoteFg:       Hex(0x828BB8),
		Link:          Hex(0x7DCFFF),
		Selection:     Hex(0x7AA2F7).WithAlpha(68),
		Scrollbar:     Hex(0xC0CAF5).WithAlpha(48),
		ScrollbarHov:  Hex(0xC0CAF5).WithAlpha(92),
		Danger:        Hex(0xF7768E),
		Success:       Hex(0x9ECE6A),
		ModalScrim:    Hex(0x07080D).WithAlpha(170),
		InputBg:       Hex(0x1F2335),
		SyntaxKeyword: Hex(0xBB9AF7),
		SyntaxString:  Hex(0x9ECE6A),
		SyntaxFunc:    Hex(0x7AA2F7),
		SyntaxNumber:  Hex(0xFF9E64),
		SyntaxComment: Hex(0x565F89),
	},
}

// All returns a copy of every built-in MarkText palette.
func All() []Palette {
	out := make([]Palette, len(builtinPalettes))
	copy(out, builtinPalettes)
	return out
}

// Get looks up a palette by ID, falling back to Cadmium Light when id is
// empty, legacy ("light"), or unrecognized.
func Get(id string) Palette {
	if id == "light" {
		id = "cadmium-light"
	}
	for _, p := range builtinPalettes {
		if p.ID == id {
			return p
		}
	}
	return builtinPalettes[0]
}

// Next returns the next palette in cycle order after currentID.
func Next(currentID string) Palette {
	for i, p := range builtinPalettes {
		if p.ID == currentID {
			return builtinPalettes[(i+1)%len(builtinPalettes)]
		}
	}
	return builtinPalettes[0]
}
