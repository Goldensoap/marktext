package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/marktext/marktext/internal/i18n"
)

func TestDefaultPreferencesUseSimplifiedChinese(t *testing.T) {
	prefs := Default()
	if prefs.Language != i18n.LocaleZhCN {
		t.Fatalf("expected default language %q, got %q", i18n.LocaleZhCN, prefs.Language)
	}
}

func TestLoadSaveAndPartialOverlay(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "preferences.json")

	// Missing config file returns Simplified Chinese defaults without error.
	initial, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load missing file failed: %v", err)
	}
	if initial.Language != i18n.LocaleZhCN {
		t.Fatalf("expected %q on missing file, got %q", i18n.LocaleZhCN, initial.Language)
	}

	// Partial JSON without "language" preserves zh-CN default and clamps values.
	writeErr := os.WriteFile(cfgPath, []byte(`{"fontSize": 99, "editorMode": "invalid"}`), 0o644)
	if writeErr != nil {
		t.Fatalf("write partial json: %v", writeErr)
	}
	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load partial file failed: %v", err)
	}
	if loaded.Language != i18n.LocaleZhCN {
		t.Fatalf("expected partial config to keep %q, got %q", i18n.LocaleZhCN, loaded.Language)
	}
	if loaded.FontSize != 32 {
		t.Fatalf("expected fontSize clamped to 32, got %d", loaded.FontSize)
	}
	if loaded.EditorMode != ModeLive {
		t.Fatalf("expected invalid mode reset to %q, got %q", ModeLive, loaded.EditorMode)
	}

	loaded.Theme = "tokyo-night"
	loaded.AddRecentFile(filepath.Join(dir, "a.md"))
	loaded.AddRecentFile(filepath.Join(dir, "b.md"))
	loaded.AddRecentFile(filepath.Join(dir, "a.md"))

	saveErr := Save(cfgPath, loaded)
	if saveErr != nil {
		t.Fatalf("Save failed: %v", saveErr)
	}

	roundTrip, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("round-trip Load failed: %v", err)
	}
	if roundTrip.Theme != "tokyo-night" {
		t.Fatalf("expected theme tokyo-night, got %q", roundTrip.Theme)
	}
	if len(roundTrip.RecentFiles) != 2 || filepath.Base(roundTrip.RecentFiles[0]) != "a.md" {
		t.Fatalf("unexpected recent files deduplication order: %v", roundTrip.RecentFiles)
	}

	// Legacy config without layoutVersion migrates old docked toolbar/status bar off,
	// while explicit toggles saved at currentLayoutVersion are preserved.
	legacyPath := filepath.Join(dir, "legacy.json")
	writeLegacyErr := os.WriteFile(legacyPath, []byte(`{"showToolbar": true, "showStatusBar": true}`), 0o644)
	if writeLegacyErr != nil {
		t.Fatalf("write legacy json: %v", writeLegacyErr)
	}
	migrated, err := Load(legacyPath)
	if err != nil {
		t.Fatalf("load legacy json: %v", err)
	}
	if migrated.ShowToolbar || migrated.ShowStatusBar {
		t.Fatalf("expected legacy config to migrate docked bars off, got toolbar=%v status=%v", migrated.ShowToolbar, migrated.ShowStatusBar)
	}
	migrated.ShowToolbar = true
	saveMigratedErr := Save(legacyPath, migrated)
	if saveMigratedErr != nil {
		t.Fatalf("save migrated json: %v", saveMigratedErr)
	}
	reloaded, err := Load(legacyPath)
	if err != nil {
		t.Fatalf("reload migrated json: %v", err)
	}
	if !reloaded.ShowToolbar {
		t.Fatalf("expected explicit ShowToolbar=true after migration to persist")
	}
}
