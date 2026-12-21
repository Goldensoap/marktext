package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/document"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
	"github.com/marktext/marktext/internal/workspace"
)

// App holds the entire UI, workspace, and preference state for a MarkText
// window. When Win is nil, all views and commands remain operable inside
// headless ui.NewTester unit tests.
type App struct {
	ConfigPath string
	Prefs      config.Preferences
	Docs       *document.Manager
	Win        *mygo.Window

	SidebarWidth         float32
	SplitPercent         float32
	OpenedFilesCollapsed bool
	StatsPopoverOpen     bool
	themeSpansVersion    int

	FolderPath    string
	FolderRoot    *workspace.Node
	Git           GitGraphState
	SearchQuery   string
	SearchCase    bool
	SearchResults workspace.SearchSummary
	lastSearchedQ string
	lastSearchedC bool

	Palette      command.State
	PrefsOpen    bool
	PrefsTab     int
	AboutOpen    bool
	TableOpen    bool
	TableRows    float64
	TableCols    float64
	LinkOpen     bool
	LinkLabel    string
	LinkURL      string
	NewEntryOpen bool
	NewEntryDir  bool
	NewEntryName string

	UnsavedOpen      bool
	unsavedTargetIdx int
	unsavedQuitAfter bool
	forceClosing     bool

	pendingToast string
	previewScrl  ui.ScrollState
}

// New constructs an App backed by configPath (empty disables disk config I/O,
// useful in tests). Preferences immediately synchronize the active i18n locale,
// defaulting to Simplified Chinese (zh-CN).
func New(configPath string, prefs config.Preferences) *App {
	prefs.Normalize()
	i18n.SetLocale(prefs.Language)

	docs := document.NewManager(prefs.EndOfLine)
	a := &App{
		ConfigPath:       configPath,
		Prefs:            prefs,
		Docs:             docs,
		Git:              newGitGraphState(),
		SidebarWidth:     float32(prefs.SidebarWidth),
		SplitPercent:     50,
		TableRows:        3,
		TableCols:        3,
		unsavedTargetIdx: -1,
	}

	if prefs.LastFolder != "" {
		_ = a.OpenFolderPath(prefs.LastFolder)
	}
	for _, f := range prefs.OpenFiles {
		_, statErr := os.Stat(f)
		if statErr == nil {
			_, _ = a.OpenFilePath(f)
		}
	}
	return a
}

// OpenStartupPaths opens every file or directory passed on the command line.
func (a *App) OpenStartupPaths(args []string) {
	for _, raw := range args {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "-") {
			continue
		}
		abs, err := filepath.Abs(trimmed)
		if err != nil {
			abs = trimmed
		}
		info, statErr := os.Stat(abs)
		if statErr != nil {
			continue
		}
		if info.IsDir() {
			_ = a.OpenFolderPath(abs)
			a.Prefs.ShowSidebar = true
			a.Prefs.SidebarTab = config.SidebarFiles
		} else {
			_, _ = a.OpenFilePath(abs)
		}
	}
}

// BindWindow attaches a live desktop window to App, wiring window close guards,
// OS menus, display-change refitting, and native MyGo locale synchronization.
func (a *App) BindWindow(win *mygo.Window) {
	a.Win = win
	a.syncMyGoLocale()
	a.syncNativeWindowAppearance()
	a.RefreshWindowChrome()

	mygo.Screen.OnDisplaysChanged(func() {
		a.EnsureWindowFitsDisplay()
	})

	win.OnClose(func(e *mygo.CloseEvent) {
		if a.forceClosing {
			a.SavePreferences()
			return
		}
		if a.Docs.HasModified() {
			e.PreventDefault()
			win.Update(func() {
				a.promptFirstUnsavedBeforeQuit()
			})
			return
		}
		a.SavePreferences()
	})
}

// ApplyStartupLayout tunes responsive sidebar width constraints to match the
// dynamically computed startup window dimensions.
func (a *App) ApplyStartupLayout(layout WindowLayout) {
	if layout.MaxSidebarWidth > 0 && int(a.SidebarWidth) > layout.MaxSidebarWidth {
		a.SidebarWidth = float32(layout.MaxSidebarWidth)
	}
}

func (a *App) syncNativeWindowAppearance() {
	pal := theme.Get(a.Prefs.Theme)
	if pal.IsDark {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeLight)
	}
	if a.Win != nil {
		_ = a.Win.SetBackgroundColor(PaletteHexColor(pal.EditorBg))
	}
}

// RefreshWindowChrome updates the OS window title and native menu bar to match
// the active document, theme, and locale.
func (a *App) RefreshWindowChrome() {
	if a.Win == nil {
		return
	}
	if a.Git.Expanded {
		title := i18n.T().GitGraph.Title
		if a.Git.Snapshot != nil && a.Git.Snapshot.RepoName != "" {
			title = a.Git.Snapshot.RepoName + " — " + title
		}
		a.Win.SetTitle(title + " — " + i18n.T().AppName)
		mygo.App.SetMenu(a.BuildMenu())
		return
	}
	tab := a.Docs.Active()
	if tab == nil {
		a.Win.SetTitle(i18n.T().AppName)
	} else {
		title := tab.Title()
		if tab.Modified() {
			title = "● " + title
		}
		a.Win.SetTitle(title + " — " + i18n.T().AppName)
	}
	mygo.App.SetMenu(a.BuildMenu())
}

func (a *App) syncMyGoLocale() {
	mygo.App.SetLanguages("zh-Hans", "en")
	if i18n.CurrentLocale() == i18n.LocaleEn {
		mygo.App.SetLocale("en")
	} else {
		mygo.App.SetLocale("zh-Hans")
	}
}

// SavePreferences persists user preferences and session paths when ConfigPath
// is configured.
func (a *App) SavePreferences() {
	a.Prefs.SidebarWidth = int(a.SidebarWidth)
	a.Prefs.LastFolder = a.FolderPath
	a.Prefs.OpenFiles = a.Docs.OpenFilePaths()
	if a.ConfigPath == "" {
		return
	}
	_ = config.Save(a.ConfigPath, a.Prefs)
}

func (a *App) updateUI(fn func()) {
	if a.Win != nil {
		a.Win.Update(fn)
		return
	}
	fn()
}

func (a *App) enqueueToast(msg string) {
	a.pendingToast = msg
}

// View renders the complete MarkText native GPU interface for one frame.
func (a *App) View(c *ui.Context) {
	pal := theme.Get(a.Prefs.Theme)
	c.SetTheme(buildWindowTheme(pal))
	c.SetMenuPresentation(ui.PopoverMenus)

	if a.pendingToast != "" {
		c.Toast(a.pendingToast)
		a.pendingToast = ""
	}

	a.handleShortcuts(c)
	a.checkAutoSave(c)

	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).Children(func() {
		if a.Prefs.ShowSidebar {
			split := ui.Split(c, &a.SidebarWidth, func() {
				a.renderSidebar(c, pal)
			}, func() {
				a.renderMainWorkspace(c, pal)
			}).SplitReset(260).SplitGap(0).SplitLimits(ui.SplitLimits{
				FirstMin:  210,
				FirstMax:  480,
				SecondMin: 360,
			}).Grow(1).MinHeight(0)
			splitMoved := split.Changed()
			if splitMoved {
				a.Prefs.SidebarWidth = int(a.SidebarWidth)
			}
		} else {
			ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
				a.renderMainWorkspace(c, pal)
			})
		}

		if a.Prefs.ShowStatusBar {
			a.renderStatusBar(c, pal)
		}
	})

	a.renderModals(c, pal)
}

func (a *App) checkAutoSave(c *ui.Context) {
	if !a.Prefs.AutoSave {
		return
	}
	delay := time.Duration(a.Prefs.AutoSaveDelayMs) * time.Millisecond
	now := c.Now()
	for _, tab := range a.Docs.Tabs {
		if tab.FilePath == "" || !tab.Modified() || tab.LastEditedAt.IsZero() {
			continue
		}
		if now.Sub(tab.LastEditedAt) >= delay {
			err := tab.SaveToDisk("", a.Prefs.EnsureTrailingNewline, a.Prefs.EndOfLine)
			if err == nil {
				a.RefreshWindowChrome()
			}
		} else {
			c.After(delay)
		}
	}
}

func (a *App) handleShortcuts(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyN) {
		a.ActionNewTab()
	}
	if c.Shortcut(ui.Cmd, ui.KeyO) {
		a.PromptOpenFile()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyO) {
		a.PromptOpenFolder()
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) {
		a.ActionSaveActive()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyS) {
		a.PromptSaveAs()
	}
	if c.Shortcut(ui.Cmd, ui.KeyE) {
		a.PromptExportHTML()
	}
	if c.Shortcut(ui.Cmd, ui.KeyW) {
		a.RequestCloseTab(a.Docs.ActiveIndex)
	}
	if c.Shortcut(ui.Cmd, ui.KeyJ) {
		a.ActionToggleSidebar()
	}
	if c.Shortcut(ui.Cmd, ui.Key0) {
		a.ActionCenterWindow()
	}
	if c.Shortcut(ui.Cmd, ui.KeySlash) {
		a.ActionToggleSourceMode()
	}
	if c.Shortcut(0, ui.KeyF8) {
		a.ActionToggleFocusMode()
	}
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		a.PrefsOpen = true
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) || c.Shortcut(0, ui.KeyF1) {
		a.Palette.Open = true
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyF) {
		a.Prefs.ShowSidebar = true
		a.Prefs.SidebarTab = config.SidebarSearch
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyG) {
		a.ActionShowGitGraphSidebar()
	}
}
