package theme

import (
	"testing"

	"github.com/marktext/marktext/internal/i18n"
)

func TestGetFallbackAndLocalizedNames(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	i18n.SetLocale(i18n.LocaleZhCN)
	def := Get("")
	if def.ID != "cadmium-light" {
		t.Fatalf("expected cadmium-light fallback, got %q", def.ID)
	}
	if def.DisplayName() != "Cadmium 浅色" {
		t.Fatalf("expected Simplified Chinese theme name 'Cadmium 浅色', got %q", def.DisplayName())
	}

	next := Next("cadmium-light")
	if next.ID == "cadmium-light" {
		t.Fatalf("expected Next to advance to another palette")
	}

	i18n.SetLocale(i18n.LocaleEn)
	if def.DisplayName() != "Cadmium Light" {
		t.Fatalf("expected English theme name 'Cadmium Light', got %q", def.DisplayName())
	}

	mat := Get("material-dark")
	if mat.ID != "material-dark" || !mat.IsDark {
		t.Fatalf("expected material-dark dark palette, got %+v", mat)
	}
}
