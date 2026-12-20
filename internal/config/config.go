// Package config manages persistent user preferences and recent workspace
// history for MarkText. New installations and partial JSON files default to
// Simplified Chinese (zh-CN).
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/marktext/marktext/internal/i18n"
)

const (
	ModeLive   = "live"
	ModeSplit  = "split"
	ModeSource = "source"
	ModeRead   = "read"

	SidebarFiles   = "files"
	SidebarOutline = "outline"
	SidebarSearch  = "search"

	EOLLF   = "lf"
	EOLCRLF = "crlf"

	maxRecentEntries = 15
)

// Preferences holds all user-configurable settings persisted to disk.
type Preferences struct {
	Language              string   `json:"language"`
	Theme                 string   `json:"theme"`
	EditorMode            string   `json:"editorMode"`
	FocusMode             bool     `json:"focusMode"`
	TypewriterMode        bool     `json:"typewriterMode"`
	FontSize              int      `json:"fontSize"`     // Points; clamped to [11, 32].
	CodeFontSize          int      `json:"codeFontSize"` // Points; clamped to [10, 28].
	LineHeight            float64  `json:"lineHeight"`   // Multiplier; clamped to [1.2, 2.4].
	TabSize               int      `json:"tabSize"`      // Spaces per indent; clamped to [2, 8].
	WordWrap              bool     `json:"wordWrap"`
	ShowLineNumbers       bool     `json:"showLineNumbers"`
	AutoSave              bool     `json:"autoSave"`
	AutoSaveDelayMs       int      `json:"autoSaveDelayMs"` // Milliseconds; clamped to [500, 60000].
	ShowSidebar           bool     `json:"showSidebar"`
	SidebarTab            string   `json:"sidebarTab"`
	SidebarWidth          int      `json:"sidebarWidth"` // Logical pixels; clamped to [180, 480].
	ShowTabBar            bool     `json:"showTabBar"`
	ShowToolbar           bool     `json:"showToolbar"`
	ShowStatusBar         bool     `json:"showStatusBar"`
	EndOfLine             string   `json:"endOfLine"`
	EnsureTrailingNewline bool     `json:"ensureTrailingNewline"`
	BulletListMarker      string   `json:"bulletListMarker"`
	WindowWidth           int      `json:"windowWidth"`  // Logical pixels; clamped to [720, 3840].
	WindowHeight          int      `json:"windowHeight"` // Logical pixels; clamped to [480, 2160].
	LastFolder            string   `json:"lastFolder"`
	OpenFiles             []string `json:"openFiles"`
	RecentFiles           []string `json:"recentFiles"`
	RecentFolders         []string `json:"recentFolders"`
}

// Default returns out-of-the-box preferences with Simplified Chinese enabled.
func Default() Preferences {
	return Preferences{
		Language:              i18n.LocaleZhCN,
		Theme:                 "cadmium-light",
		EditorMode:            ModeLive,
		FocusMode:             false,
		TypewriterMode:        false,
		FontSize:              16,
		CodeFontSize:          14,
		LineHeight:            1.6,
		TabSize:               4,
		WordWrap:              true,
		ShowLineNumbers:       true,
		AutoSave:              false,
		AutoSaveDelayMs:       3000,
		ShowSidebar:           true,
		SidebarTab:            SidebarFiles,
		SidebarWidth:          250,
		ShowTabBar:            true,
		ShowToolbar:           true,
		ShowStatusBar:         true,
		EndOfLine:             EOLLF,
		EnsureTrailingNewline: true,
		BulletListMarker:      "-",
		WindowWidth:           1280,
		WindowHeight:          820,
		OpenFiles:             []string{},
		RecentFiles:           []string{},
		RecentFolders:         []string{},
	}
}

// Normalize clamps out-of-range numeric settings and replaces invalid enum
// values with safe defaults so corrupted config files cannot break layout.
func (p *Preferences) Normalize() {
	p.Language = i18n.NormalizeLocale(p.Language)
	if strings.TrimSpace(p.Theme) == "" {
		p.Theme = "cadmium-light"
	}
	switch p.EditorMode {
	case ModeLive, ModeSplit, ModeSource, ModeRead:
	default:
		p.EditorMode = ModeLive
	}
	switch p.SidebarTab {
	case SidebarFiles, SidebarOutline, SidebarSearch:
	default:
		p.SidebarTab = SidebarFiles
	}
	switch p.EndOfLine {
	case EOLLF, EOLCRLF:
	default:
		p.EndOfLine = EOLLF
	}
	switch p.BulletListMarker {
	case "-", "*", "+":
	default:
		p.BulletListMarker = "-"
	}
	p.FontSize = clampInt(p.FontSize, 11, 32, 16)
	p.CodeFontSize = clampInt(p.CodeFontSize, 10, 28, 14)
	if p.LineHeight < 1.2 || p.LineHeight > 2.4 {
		p.LineHeight = 1.6
	}
	p.TabSize = clampInt(p.TabSize, 2, 8, 4)
	p.AutoSaveDelayMs = clampInt(p.AutoSaveDelayMs, 500, 60000, 3000)
	p.SidebarWidth = clampInt(p.SidebarWidth, 180, 480, 250)
	p.WindowWidth = clampInt(p.WindowWidth, 720, 3840, 1280)
	p.WindowHeight = clampInt(p.WindowHeight, 480, 2160, 820)
	if p.OpenFiles == nil {
		p.OpenFiles = []string{}
	}
	if p.RecentFiles == nil {
		p.RecentFiles = []string{}
	}
	if p.RecentFolders == nil {
		p.RecentFolders = []string{}
	}
}

// AddRecentFile moves path to the front of RecentFiles, deduplicating and
// capping history at maxRecentEntries.
func (p *Preferences) AddRecentFile(path string) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return
	}
	p.RecentFiles = prependUnique(p.RecentFiles, filepath.Clean(cleaned), maxRecentEntries)
}

// AddRecentFolder moves dir to the front of RecentFolders, deduplicating and
// capping history at maxRecentEntries.
func (p *Preferences) AddRecentFolder(dir string) {
	cleaned := strings.TrimSpace(dir)
	if cleaned == "" {
		return
	}
	p.RecentFolders = prependUnique(p.RecentFolders, filepath.Clean(cleaned), maxRecentEntries)
}

// ClearRecent empties both recent file and folder histories.
func (p *Preferences) ClearRecent() {
	p.RecentFiles = []string{}
	p.RecentFolders = []string{}
}

// DefaultPath returns the OS-specific path to preferences.json.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "marktext", "preferences.json"), nil
}

// Load reads preferences from path. Missing files return Default() without
// error; existing files overlay Default() so omitted fields keep defaults.
func Load(path string) (Preferences, error) {
	prefs := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return prefs, nil
		}
		return prefs, err
	}
	unmarshalErr := json.Unmarshal(data, &prefs)
	if unmarshalErr != nil {
		return Default(), unmarshalErr
	}
	prefs.Normalize()
	return prefs, nil
}

// Save writes preferences atomically to path using a sibling temporary file.
func Save(path string, prefs Preferences) error {
	prefs.Normalize()
	dir := filepath.Dir(path)
	mkdirErr := os.MkdirAll(dir, 0o755)
	if mkdirErr != nil {
		return mkdirErr
	}
	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	writeErr := os.WriteFile(tmp, data, 0o644)
	if writeErr != nil {
		return writeErr
	}
	return os.Rename(tmp, path)
}

func clampInt(v, minVal, maxVal, fallback int) int {
	if v == 0 {
		return fallback
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func prependUnique(list []string, item string, limit int) []string {
	out := make([]string, 0, min(len(list)+1, limit))
	out = append(out, item)
	for _, existing := range list {
		if slices.Contains(out, existing) {
			continue
		}
		out = append(out, existing)
		if len(out) >= limit {
			break
		}
	}
	return out
}
