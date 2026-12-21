package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/document"
	"github.com/marktext/marktext/internal/i18n"
	mdutil "github.com/marktext/marktext/internal/markdown"
	"github.com/marktext/marktext/internal/theme"
	"github.com/marktext/marktext/internal/workspace"
)

// SelectTab activates tab idx and prepares its buffers for the current editor mode.
func (a *App) SelectTab(idx int) {
	if idx < 0 || idx >= len(a.Docs.Tabs) {
		return
	}
	a.Docs.ActiveIndex = idx
	a.Git.Expanded = false
	a.Git.autoExpandPending = false
	tab := a.Docs.Active()
	if tab != nil {
		tab.PrepareForMode(a.Prefs.EditorMode)
	}
	a.RefreshWindowChrome()
}

// ActionNewTab opens and focuses a fresh untitled Markdown tab.
func (a *App) ActionNewTab() *document.Tab {
	tab := a.Docs.NewUntitled("")
	a.Git.Expanded = false
	a.Git.autoExpandPending = false
	tab.PrepareForMode(a.Prefs.EditorMode)
	a.RefreshWindowChrome()
	return tab
}

// OpenFilePath loads a Markdown file from disk into a tab and records it in
// recent file history.
func (a *App) OpenFilePath(path string) (*document.Tab, error) {
	tab, err := a.Docs.OpenFile(path)
	if err != nil {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.OpenError, err.Error()))
		return nil, err
	}
	tab.PrepareForMode(a.Prefs.EditorMode)
	a.Git.Expanded = false
	a.Git.autoExpandPending = false
	a.Prefs.AddRecentFile(tab.FilePath)
	if a.Win != nil {
		_ = mygo.App.AddRecentDocument(tab.FilePath)
	}
	a.SavePreferences()
	a.RefreshWindowChrome()
	return tab, nil
}

// OpenFolderPath loads dir into the workspace sidebar file tree.
func (a *App) OpenFolderPath(dir string) error {
	tree, err := workspace.LoadTree(dir, nil)
	if err != nil {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.OpenError, err.Error()))
		return err
	}
	a.FolderPath = tree.Path
	a.FolderRoot = tree
	a.OnWorkspaceFolderChanged(tree.Path)
	a.Prefs.LastFolder = tree.Path
	a.Prefs.AddRecentFolder(tree.Path)
	a.SavePreferences()
	a.RefreshWindowChrome()
	return nil
}

// ReloadFolderTree rescans the current workspace directory while preserving
// expanded subfolder states.
func (a *App) ReloadFolderTree() {
	if a.FolderPath == "" {
		return
	}
	openMap := workspace.CollectOpenDirs(a.FolderRoot)
	tree, err := workspace.LoadTree(a.FolderPath, openMap)
	if err == nil {
		a.FolderRoot = tree
	}
}

// PromptOpenFile opens the native OS file picker asynchronously.
func (a *App) PromptOpenFile() {
	if a.Win == nil {
		return
	}
	win := a.Win
	title := i18n.T().Menu.OpenFile
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win,
			Title:  title,
			Filters: []mygo.FileFilter{
				{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown", "mkdn", "mkd", "txt"}},
			},
			Multiple: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.updateUI(func() {
			for _, p := range paths {
				_, _ = a.OpenFilePath(p)
			}
		})
	}()
}

// PromptOpenFolder opens the native OS directory picker asynchronously.
func (a *App) PromptOpenFolder() {
	if a.Win == nil {
		return
	}
	win := a.Win
	title := i18n.T().Menu.OpenFolder
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     title,
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.updateUI(func() {
			_ = a.OpenFolderPath(paths[0])
			a.Prefs.ShowSidebar = true
			a.Prefs.SidebarTab = config.SidebarFiles
		})
	}()
}

// ActionSaveActive writes the active tab to its existing FilePath, or opens the
// Save As dialog when the tab is untitled.
func (a *App) ActionSaveActive() {
	tab := a.Docs.Active()
	if tab == nil {
		return
	}
	if tab.FilePath == "" {
		a.PromptSaveAs()
		return
	}
	_ = a.SaveTabToPath(tab, tab.FilePath)
}

// ActionSaveAll writes every modified disk-backed tab to disk.
func (a *App) ActionSaveAll() {
	for _, tab := range a.Docs.Tabs {
		if tab.FilePath != "" && tab.Modified() {
			_ = a.SaveTabToPath(tab, tab.FilePath)
		}
	}
}

// SaveTabToPath saves tab to path, refreshes sidebar trees if inside the
// workspace folder, and shows a localized toast on completion.
func (a *App) SaveTabToPath(tab *document.Tab, path string) error {
	err := tab.SaveToDisk(path, a.Prefs.EnsureTrailingNewline, a.Prefs.EndOfLine)
	if err != nil {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.SaveError, err.Error()))
		return err
	}
	a.Prefs.AddRecentFile(tab.FilePath)
	a.ReloadFolderTree()
	if a.Git.RepoRoot != "" && (a.Prefs.SidebarTab == config.SidebarGit || a.Git.Expanded) {
		a.RefreshGitGraph()
	}
	a.SavePreferences()
	a.RefreshWindowChrome()
	a.enqueueToast(i18n.T().Status.Saved + " · " + tab.Title())
	return nil
}

// PromptSaveAs asks the OS save dialog for a destination path and writes the
// active tab there.
func (a *App) PromptSaveAs() {
	if a.Win == nil {
		return
	}
	win := a.Win
	tab := a.Docs.Active()
	if tab == nil {
		return
	}
	defaultName := tab.Title()
	if filepath.Ext(defaultName) == "" {
		defaultName += ".md"
	}
	if a.FolderPath != "" && tab.FilePath == "" {
		defaultName = filepath.Join(a.FolderPath, defaultName)
	} else if tab.FilePath != "" {
		defaultName = tab.FilePath
	}

	title := i18n.T().Menu.SaveAs
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       title,
			DefaultPath: defaultName,
			Filters: []mygo.FileFilter{
				{Name: "Markdown", Extensions: []string{"md", "markdown"}},
			},
		})
		if err != nil || dest == "" {
			return
		}
		a.updateUI(func() {
			_ = a.SaveTabToPath(tab, dest)
			if a.unsavedQuitAfter {
				a.continueQuitAfterSave()
			}
		})
	}()
}

// ExportActiveHTMLTo writes a standalone HTML export of the active tab to dest.
func (a *App) ExportActiveHTMLTo(dest string) error {
	tab := a.Docs.Active()
	if tab == nil {
		return os.ErrInvalid
	}
	pal := theme.Get(a.Prefs.Theme)
	docTitle := strings.TrimSuffix(tab.Title(), filepath.Ext(tab.Title()))
	htmlOut := mdutil.ExportHTML(docTitle, tab.Markdown(), pal.IsDark)
	err := os.WriteFile(dest, []byte(htmlOut), 0o644)
	if err != nil {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.SaveError, err.Error()))
		return err
	}
	a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.ExportSuccess, dest))
	return nil
}

// PromptExportHTML opens an OS save dialog to export the active tab as HTML.
func (a *App) PromptExportHTML() {
	if a.Win == nil {
		return
	}
	win := a.Win
	tab := a.Docs.Active()
	if tab == nil {
		return
	}
	base := strings.TrimSuffix(tab.Title(), filepath.Ext(tab.Title())) + ".html"
	if tab.FilePath != "" {
		base = filepath.Join(filepath.Dir(tab.FilePath), base)
	}
	title := i18n.T().Menu.ExportHTML
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       title,
			DefaultPath: base,
			Filters: []mygo.FileFilter{
				{Name: "HTML", Extensions: []string{"html", "htm"}},
			},
		})
		if err != nil || dest == "" {
			return
		}
		a.updateUI(func() {
			_ = a.ExportActiveHTMLTo(dest)
		})
	}()
}

// RequestCloseTab closes idx immediately if clean, or opens the unsaved-changes
// confirmation alert when modified.
func (a *App) RequestCloseTab(idx int) {
	if idx < 0 || idx >= len(a.Docs.Tabs) {
		return
	}
	if !a.Docs.Tabs[idx].Modified() {
		a.Docs.CloseAt(idx)
		a.RefreshWindowChrome()
		return
	}
	a.unsavedTargetIdx = idx
	a.unsavedQuitAfter = false
	a.UnsavedOpen = true
}

func (a *App) promptFirstUnsavedBeforeQuit() {
	for i, tab := range a.Docs.Tabs {
		if tab.Modified() {
			a.Docs.ActiveIndex = i
			a.unsavedTargetIdx = i
			a.unsavedQuitAfter = true
			a.UnsavedOpen = true
			return
		}
	}
	if a.Win != nil {
		a.forceClosing = true
		a.Win.Close()
	}
}

func (a *App) continueQuitAfterSave() {
	for i, tab := range a.Docs.Tabs {
		if tab.Modified() {
			a.Docs.ActiveIndex = i
			a.unsavedTargetIdx = i
			a.unsavedQuitAfter = true
			a.UnsavedOpen = true
			return
		}
	}
	a.unsavedQuitAfter = false
	if a.Win != nil {
		a.forceClosing = true
		a.Win.Close()
	}
}

// ActionSetMode switches between Live (WYSIWYG), Split, Source, and Read modes,
// synchronizing buffers so no edits are lost.
func (a *App) ActionSetMode(mode string) {
	switch mode {
	case config.ModeLive, config.ModeSplit, config.ModeSource, config.ModeRead:
	default:
		return
	}
	tab := a.Docs.Active()
	if tab != nil {
		tab.PrepareForMode(mode)
	}
	a.Prefs.EditorMode = mode
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionToggleSourceMode toggles between WYSIWYG Live mode and Source Code mode.
func (a *App) ActionToggleSourceMode() {
	if a.Prefs.EditorMode == config.ModeSource {
		a.ActionSetMode(config.ModeLive)
		return
	}
	a.ActionSetMode(config.ModeSource)
}

// ActionToggleFocusMode toggles distraction-free centered focus column width.
func (a *App) ActionToggleFocusMode() {
	a.Prefs.FocusMode = !a.Prefs.FocusMode
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionToggleTypewriterMode toggles comfortable vertical reading padding.
func (a *App) ActionToggleTypewriterMode() {
	a.Prefs.TypewriterMode = !a.Prefs.TypewriterMode
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionToggleSidebar shows or hides the left workspace/outline/search panel.
func (a *App) ActionToggleSidebar() {
	a.Prefs.ShowSidebar = !a.Prefs.ShowSidebar
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionSetTheme switches the active MarkText color palette and updates the
// native window frame appearance.
func (a *App) ActionSetTheme(themeID string) {
	p := theme.Get(themeID)
	a.Prefs.Theme = p.ID
	a.themeSpansVersion++
	if a.Win != nil {
		a.syncNativeWindowAppearance()
	}
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionCenterWindow dynamically resizes and centers the window within the
// current display's usable work area.
func (a *App) ActionCenterWindow() {
	if a.Win == nil {
		return
	}
	if a.Win.IsFullScreen() {
		a.Win.SetFullScreen(false)
	}
	if a.Win.IsMaximized() {
		a.Win.Unmaximize()
	}
	disp := mygo.Screen.DisplayMatching(a.Win.Bounds())
	if disp.WorkArea.Width <= 0 || disp.WorkArea.Height <= 0 {
		disp = ActiveTargetDisplay()
	}
	layout := ComputeCenteredWindowLayout(disp.WorkArea)
	a.ApplyStartupLayout(layout)
	a.Win.SetMinimumSize(layout.MinWidth, layout.MinHeight)
	if layout.HasPosition {
		a.Win.SetBounds(layout.Bounds)
	} else {
		a.Win.SetSize(layout.Bounds.Width, layout.Bounds.Height)
		a.Win.Center()
	}
}

// EnsureWindowFitsDisplay refits and re-centers the window when display
// topology or DPI scaling changes leave the window overflowing the screen.
func (a *App) EnsureWindowFitsDisplay() {
	if a.Win == nil || a.Win.IsMaximized() || a.Win.IsFullScreen() {
		return
	}
	cur := a.Win.Bounds()
	disp := mygo.Screen.DisplayMatching(cur)
	if disp.WorkArea.Width <= 0 || disp.WorkArea.Height <= 0 {
		disp = ActiveTargetDisplay()
	}
	if NeedsDisplayRefit(cur, disp.WorkArea) {
		layout := ComputeCenteredWindowLayout(disp.WorkArea)
		a.ApplyStartupLayout(layout)
		a.Win.SetMinimumSize(layout.MinWidth, layout.MinHeight)
		if layout.HasPosition {
			a.Win.SetBounds(layout.Bounds)
		} else {
			a.Win.Center()
		}
	}
}

// ActionCycleTheme advances to the next built-in MarkText palette.
func (a *App) ActionCycleTheme() {
	next := theme.Next(a.Prefs.Theme)
	a.ActionSetTheme(next.ID)
}

// ActionSetLanguage switches UI locale at runtime (e.g. "zh-CN" or "en") and
// updates native OS menus and MyGo glyph locale immediately.
func (a *App) ActionSetLanguage(code string) {
	norm := i18n.SetLocale(code)
	a.Prefs.Language = norm
	if a.Win != nil {
		a.syncMyGoLocale()
	}
	a.SavePreferences()
	a.RefreshWindowChrome()
}

// ActionOpenFind opens the editor's native Find/Replace bar, switching out of
// Read-only mode or WYSIWYG into Split/Source when needed so search highlights
// line matches directly.
func (a *App) ActionOpenFind() {
	tab := a.Docs.Active()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive || a.Prefs.EditorMode == config.ModeRead {
		a.ActionSetMode(config.ModeSplit)
	}
	tab.Source.Find("")
}

// ActionJumpToHeading scrolls the active editor to the selected TOC heading.
func (a *App) ActionJumpToHeading(h mdutil.Heading, headingOrdinal int) {
	tab := a.Docs.Active()
	if tab == nil {
		return
	}
	switch a.Prefs.EditorMode {
	case config.ModeLive:
		seen := 0
		paraIdx := 0
		for _, p := range tab.Rich.Text().Paragraphs() {
			if p.Style.Heading > 0 {
				if seen == headingOrdinal {
					tab.Rich.ScrollToParagraph(paraIdx, ui.ScrollNearest)
					return
				}
				seen++
			}
			paraIdx++
		}
	case config.ModeRead:
		tab.Preview.Anchor = h.Text
		tab.Preview.AnchorVersion++
	default:
		tab.Source.GoTo(editor.Pos{Line: max(0, h.Line-1), Col: 0})
	}
}

// ActionOpenSearchHit opens the file of a workspace search match and positions
// the caret on the matched line and column.
func (a *App) ActionOpenSearchHit(hit workspace.SearchHit) {
	tab, err := a.OpenFilePath(hit.Path)
	if err != nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive || a.Prefs.EditorMode == config.ModeRead {
		a.ActionSetMode(config.ModeSplit)
	}
	tab.Source.GoTo(editor.Pos{
		Line: max(0, hit.Line-1),
		Col:  max(0, hit.Column-1),
	})
}

// ActionOpenMarkdownGuide opens an untitled tab pre-filled with the localized
// Markdown syntax showcase.
func (a *App) ActionOpenMarkdownGuide() {
	tab := a.Docs.NewUntitled(i18n.T().Dialog.ReferenceSample)
	tab.PrepareForMode(a.Prefs.EditorMode)
	a.RefreshWindowChrome()
}

// Formatting actions dispatch to ui/richtext in WYSIWYG mode and to
// selection-preserving Markdown source transforms in Split/Source modes.

func (a *App) editableActiveTab() *document.Tab {
	if a.Prefs.EditorMode == config.ModeRead {
		return nil
	}
	return a.Docs.Active()
}

func (a *App) ActionFormatBold() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleBold()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleInline(src, s, e, "**")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatItalic() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleItalic()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleInline(src, s, e, "*")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatStrike() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleStrikethrough()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleInline(src, s, e, "~~")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatHighlight() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleUnderline()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleInline(src, s, e, "==")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatInlineCode() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleCode()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleInline(src, s, e, "`")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatCodeFence() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleCodeBlock()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.WrapCodeFence(src, s, e, "")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatQuote() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleQuote()
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleLinePrefix(src, s, e, "> ")
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatBulletList() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleList(richtext.Bullets)
		tab.MarkRichEdited()
	} else {
		marker := a.Prefs.BulletListMarker + " "
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleLinePrefix(src, s, e, marker)
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatOrderedList() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleList(richtext.Numbers)
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(mdutil.ToggleOrderedList)
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatTaskList() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.ToggleList(richtext.Tasks)
		tab.MarkRichEdited()
	} else {
		prefix := a.Prefs.BulletListMarker + " [ ] "
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ToggleLinePrefix(src, s, e, prefix)
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionFormatHeading(level int) {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		cur := tab.Rich.Formatting().Paragraph.Heading
		if cur == level && level > 0 {
			tab.Rich.SetHeading(0)
		} else {
			tab.Rich.SetHeading(level)
		}
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.SetHeading(src, s, e, level)
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionShiftHeading(delta int) {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		cur := tab.Rich.Formatting().Paragraph.Heading
		next := cur + delta
		if cur == 0 && delta < 0 {
			next = 1
		} else if cur == 0 && delta > 0 {
			next = 2
		}
		tab.Rich.SetHeading(max(0, min(6, next)))
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.ShiftHeading(src, s, e, delta)
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionInsertTable(rows, cols int) {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	snippet := mdutil.BuildTable(rows, cols)
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.Insert(richtext.ParseMarkdown(snippet))
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			prefix := ""
			if s > 0 && src[s-1] != '\n' {
				prefix = "\n\n"
			}
			inserted := prefix + snippet
			out := src[:s] + inserted + src[e:]
			pos := s + len(inserted)
			return mdutil.SelectionResult{Text: out, SelStart: pos, SelEnd: pos}
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionInsertLink(label, url string) {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	cleanURL := strings.TrimSpace(url)
	if cleanURL == "" {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		anchor, caret := tab.Rich.Selection()
		if anchor == caret && strings.TrimSpace(label) != "" {
			tab.Rich.Insert(richtext.TextOf(richtext.Paragraph{
				Runs: []richtext.Run{{
					Text:       strings.TrimSpace(label),
					Attributes: richtext.Attributes{Link: cleanURL},
				}},
			}))
		} else {
			tab.Rich.SetLink(cleanURL)
		}
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			return mdutil.InsertLink(src, s, e, label, cleanURL)
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionInsertHorizontalRule() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.InsertText("\n---\n")
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(func(src string, s, e int) mdutil.SelectionResult {
			rule := "\n---\n"
			out := src[:s] + rule + src[e:]
			pos := s + len(rule)
			return mdutil.SelectionResult{Text: out, SelStart: pos, SelEnd: pos}
		})
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionInsertFrontMatter() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	tab.SyncToSource()
	src := tab.Source.Buffer.String()
	if strings.HasPrefix(strings.TrimSpace(src), "---") {
		return
	}
	fm := "---\ntitle: " + tab.Title() + "\n---\n\n"
	tab.Source.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: fm})
	tab.RecordSourceChanges()
	if a.Prefs.EditorMode == config.ModeLive {
		tab.SyncToRich()
	}
	a.RefreshWindowChrome()
}

func (a *App) ActionClearFormat() {
	tab := a.editableActiveTab()
	if tab == nil {
		return
	}
	if a.Prefs.EditorMode == config.ModeLive {
		tab.Rich.Format(func(attr *richtext.Attributes) {
			*attr = richtext.Attributes{}
		})
		tab.MarkRichEdited()
	} else {
		tab.ApplySourceTransform(mdutil.ClearInlineFormat)
	}
	a.RefreshWindowChrome()
}
