package i18n

import "testing"

func TestDefaultLocaleIsSimplifiedChinese(t *testing.T) {
	t.Cleanup(func() { SetLocale(LocaleZhCN) })

	SetLocale("")
	if got := CurrentLocale(); got != LocaleZhCN {
		t.Fatalf("expected default locale %q, got %q", LocaleZhCN, got)
	}
	if got := T().Menu.File; got != "文件" {
		t.Fatalf("expected Simplified Chinese File menu %q, got %q", "文件", got)
	}
	if got := T().Preferences.Title; got != "偏好设置" {
		t.Fatalf("expected Simplified Chinese Preferences title %q, got %q", "偏好设置", got)
	}
}

func TestLocaleSwitchAndFallback(t *testing.T) {
	t.Cleanup(func() { SetLocale(LocaleZhCN) })

	applied := SetLocale("en-US")
	if applied != LocaleEn {
		t.Fatalf("expected en-US to normalize to %q, got %q", LocaleEn, applied)
	}
	if got := T().Menu.File; got != "File" {
		t.Fatalf("expected English File menu, got %q", got)
	}

	fallback := SetLocale("unknown-locale")
	if fallback != LocaleZhCN {
		t.Fatalf("expected unknown locale to fall back to %q, got %q", LocaleZhCN, fallback)
	}
	if got := T().Menu.Save; got != "保存" {
		t.Fatalf("expected Simplified Chinese Save label, got %q", got)
	}
}
