// Package theme defines MarkText's built-in color palettes for light and dark
// modes using authentic MarkText palette values.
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

// Palette holds semantic surface, text, border, and syntax accent colors for
// one MarkText theme.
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
	SidebarActive RGBA
	ToolbarBg     RGBA
	TabBarBg      RGBA
	TabActiveBg   RGBA
	StatusBarBg   RGBA
	Border        RGBA
	CodeBg        RGBA
	CodeFg        RGBA
	Heading       RGBA
	QuoteBorder   RGBA
	QuoteFg       RGBA
	Link          RGBA
	Danger        RGBA
	Success       RGBA
	ModalScrim    RGBA
	InputBg       RGBA
}

// DisplayName returns the localized name of the palette for the active locale.
func (p Palette) DisplayName() string {
	if i18n.CurrentLocale() == i18n.LocaleEn {
		return p.NameEn
	}
	return p.NameZhCN
}

var builtinPalettes = []Palette{
	{
		ID:            "cadmium-light",
		NameZhCN:      "Cadmium 浅色",
		NameEn:        "Cadmium Light",
		IsDark:        false,
		Accent:        Hex(0x33B579),
		AccentHover:   Hex(0x289E68),
		AccentSoft:    Hex(0xE8F7F0),
		EditorBg:      Hex(0xFFFFFF),
		EditorFg:      Hex(0x2C3E50),
		EditorMuted:   Hex(0x7F8C8D),
		SidebarBg:     Hex(0xF5F7F9),
		SidebarFg:     Hex(0x34495E),
		SidebarActive: Hex(0xE6F4EC),
		ToolbarBg:     Hex(0xFAFBFD),
		TabBarBg:      Hex(0xEEF1F5),
		TabActiveBg:   Hex(0xFFFFFF),
		StatusBarBg:   Hex(0xF5F7F9),
		Border:        Hex(0xE1E5EB),
		CodeBg:        Hex(0xF3F5F8),
		CodeFg:        Hex(0xC7254E),
		Heading:       Hex(0x1F2D3D),
		QuoteBorder:   Hex(0x33B579),
		QuoteFg:       Hex(0x5E6D82),
		Link:          Hex(0x2583C6),
		Danger:        Hex(0xE74C3C),
		Success:       Hex(0x27AE60),
		ModalScrim:    Hex(0x10161F).WithAlpha(130),
		InputBg:       Hex(0xFFFFFF),
	},
	{
		ID:            "graphite",
		NameZhCN:      "Graphite 浅色",
		NameEn:        "Graphite Light",
		IsDark:        false,
		Accent:        Hex(0x6886AA),
		AccentHover:   Hex(0x567396),
		AccentSoft:    Hex(0xE6ECF3),
		EditorBg:      Hex(0xF7F7F7),
		EditorFg:      Hex(0x2B3032),
		EditorMuted:   Hex(0x7A8288),
		SidebarBg:     Hex(0xECECEC),
		SidebarFg:     Hex(0x3B4043),
		SidebarActive: Hex(0xDFE5EC),
		ToolbarBg:     Hex(0xF2F2F2),
		TabBarBg:      Hex(0xE5E5E5),
		TabActiveBg:   Hex(0xF7F7F7),
		StatusBarBg:   Hex(0xECECEC),
		Border:        Hex(0xD8DCE0),
		CodeBg:        Hex(0xEAECEF),
		CodeFg:        Hex(0x505558),
		Heading:       Hex(0x4A678A),
		QuoteBorder:   Hex(0x6886AA),
		QuoteFg:       Hex(0x677077),
		Link:          Hex(0x5276A0),
		Danger:        Hex(0xD9534F),
		Success:       Hex(0x4B9E6D),
		ModalScrim:    Hex(0x1A1E22).WithAlpha(130),
		InputBg:       Hex(0xFFFFFF),
	},
	{
		ID:            "ulysses",
		NameZhCN:      "Ulysses 浅色",
		NameEn:        "Ulysses Light",
		IsDark:        false,
		Accent:        Hex(0x0C8BBA),
		AccentHover:   Hex(0x09759E),
		AccentSoft:    Hex(0xE2F2F8),
		EditorBg:      Hex(0xF3F3F3),
		EditorFg:      Hex(0x3C3C3C),
		EditorMuted:   Hex(0x7E7E7E),
		SidebarBg:     Hex(0xEAEAEA),
		SidebarFg:     Hex(0x4A4A4A),
		SidebarActive: Hex(0xDCECF3),
		ToolbarBg:     Hex(0xEFEFEF),
		TabBarBg:      Hex(0xE3E3E3),
		TabActiveBg:   Hex(0xF3F3F3),
		StatusBarBg:   Hex(0xEAEAEA),
		Border:        Hex(0xD6D6D6),
		CodeBg:        Hex(0xE6E9EC),
		CodeFg:        Hex(0x0A6F94),
		Heading:       Hex(0x0C8BBA),
		QuoteBorder:   Hex(0x0C8BBA),
		QuoteFg:       Hex(0x6E6E6E),
		Link:          Hex(0x0C8BBA),
		Danger:        Hex(0xE05A5A),
		Success:       Hex(0x1A9F7F),
		ModalScrim:    Hex(0x181C20).WithAlpha(130),
		InputBg:       Hex(0xFAFAFA),
	},
	{
		ID:            "dark",
		NameZhCN:      "Cadmium 深色",
		NameEn:        "Cadmium Dark",
		IsDark:        true,
		Accent:        Hex(0x409EFF),
		AccentHover:   Hex(0x5AABFF),
		AccentSoft:    Hex(0x25384C),
		EditorBg:      Hex(0x282828),
		EditorFg:      Hex(0xE0E0E0),
		EditorMuted:   Hex(0x8F9499),
		SidebarBg:     Hex(0x212121),
		SidebarFg:     Hex(0xC6C8CC),
		SidebarActive: Hex(0x2D3844),
		ToolbarBg:     Hex(0x242424),
		TabBarBg:      Hex(0x1D1D1D),
		TabActiveBg:   Hex(0x282828),
		StatusBarBg:   Hex(0x202020),
		Border:        Hex(0x383A3D),
		CodeBg:        Hex(0x343638),
		CodeFg:        Hex(0xF8F8F2),
		Heading:       Hex(0x79BBFF),
		QuoteBorder:   Hex(0x409EFF),
		QuoteFg:       Hex(0xA0A5AB),
		Link:          Hex(0x66B1FF),
		Danger:        Hex(0xF56C6C),
		Success:       Hex(0x67C23A),
		ModalScrim:    Hex(0x000000).WithAlpha(165),
		InputBg:       Hex(0x303336),
	},
	{
		ID:            "one-dark",
		NameZhCN:      "One Dark",
		NameEn:        "One Dark",
		IsDark:        true,
		Accent:        Hex(0x568AF2),
		AccentHover:   Hex(0x6C9BF4),
		AccentSoft:    Hex(0x2C384E),
		EditorBg:      Hex(0x282C34),
		EditorFg:      Hex(0xABB2BF),
		EditorMuted:   Hex(0x6B727D),
		SidebarBg:     Hex(0x21252B),
		SidebarFg:     Hex(0x9DA5B4),
		SidebarActive: Hex(0x2C313A),
		ToolbarBg:     Hex(0x242830),
		TabBarBg:      Hex(0x1E2227),
		TabActiveBg:   Hex(0x282C34),
		StatusBarBg:   Hex(0x21252B),
		Border:        Hex(0x363B44),
		CodeBg:        Hex(0x323842),
		CodeFg:        Hex(0xE5C07B),
		Heading:       Hex(0x61AFEF),
		QuoteBorder:   Hex(0xE2C08D),
		QuoteFg:       Hex(0x848B98),
		Link:          Hex(0x61AFEF),
		Danger:        Hex(0xE06C75),
		Success:       Hex(0x98C379),
		ModalScrim:    Hex(0x090B0E).WithAlpha(170),
		InputBg:       Hex(0x1E2228),
	},
	{
		ID:            "tokyo-night",
		NameZhCN:      "Tokyo Night",
		NameEn:        "Tokyo Night",
		IsDark:        true,
		Accent:        Hex(0x7AA2F7),
		AccentHover:   Hex(0x8FB2FA),
		AccentSoft:    Hex(0x252D46),
		EditorBg:      Hex(0x1A1B26),
		EditorFg:      Hex(0xC0CAF5),
		EditorMuted:   Hex(0x667099),
		SidebarBg:     Hex(0x16161E),
		SidebarFg:     Hex(0xA9B1D6),
		SidebarActive: Hex(0x24283B),
		ToolbarBg:     Hex(0x181924),
		TabBarBg:      Hex(0x13141C),
		TabActiveBg:   Hex(0x1A1B26),
		StatusBarBg:   Hex(0x15161E),
		Border:        Hex(0x2A2F45),
		CodeBg:        Hex(0x24283B),
		CodeFg:        Hex(0x7DCFFF),
		Heading:       Hex(0xBB9AF7),
		QuoteBorder:   Hex(0x7AA2F7),
		QuoteFg:       Hex(0x828BB8),
		Link:          Hex(0x7DCFFF),
		Danger:        Hex(0xF7768E),
		Success:       Hex(0x9ECE6A),
		ModalScrim:    Hex(0x07080D).WithAlpha(175),
		InputBg:       Hex(0x222536),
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
