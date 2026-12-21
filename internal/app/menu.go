package app

import (
	"github.com/egoist/mygo"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
)

// BuildMenu constructs the localized native OS menu bar for MarkText.
func (a *App) BuildMenu() *mygo.Menu {
	tr := i18n.T()
	hasTab := a.Docs.Active() != nil
	canEdit := hasTab && a.Prefs.EditorMode != config.ModeRead

	recentItems := make([]*mygo.MenuItem, 0, len(a.Prefs.RecentFiles)+len(a.Prefs.RecentFolders)+2)
	for _, filePath := range a.Prefs.RecentFiles {
		p := filePath
		recentItems = append(recentItems, &mygo.MenuItem{
			Label: p,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				_, _ = a.OpenFilePath(p)
			},
		})
	}
	if len(a.Prefs.RecentFiles) > 0 && len(a.Prefs.RecentFolders) > 0 {
		recentItems = append(recentItems, mygo.Separator())
	}
	for _, dirPath := range a.Prefs.RecentFolders {
		d := dirPath
		recentItems = append(recentItems, &mygo.MenuItem{
			Label: d,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				_ = a.OpenFolderPath(d)
			},
		})
	}
	if len(recentItems) > 0 {
		recentItems = append(recentItems, mygo.Separator())
	}
	recentItems = append(recentItems, &mygo.MenuItem{
		Label:    tr.Menu.ClearRecent,
		Disabled: len(a.Prefs.RecentFiles) == 0 && len(a.Prefs.RecentFolders) == 0,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.Prefs.ClearRecent()
			if a.Win != nil {
				_ = mygo.App.ClearRecentDocuments()
			}
			a.SavePreferences()
			a.RefreshWindowChrome()
		},
	})

	palettes := theme.All()
	themeItems := make([]*mygo.MenuItem, 0, len(palettes))
	for _, p := range palettes {
		candidate := p
		themeItems = append(themeItems, &mygo.MenuItem{
			Label:   candidate.DisplayName(),
			Type:    mygo.MenuItemRadio,
			Checked: a.Prefs.Theme == candidate.ID,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ActionSetTheme(candidate.ID)
			},
		})
	}

	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{
			Label: tr.Menu.File,
			Submenu: []*mygo.MenuItem{
				{
					Label:       tr.Menu.NewTab,
					Accelerator: "CmdOrCtrl+N",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.ActionNewTab() },
				},
				{
					Label:       tr.Menu.OpenFile,
					Accelerator: "CmdOrCtrl+O",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.PromptOpenFile() },
				},
				{
					Label:       tr.Menu.OpenFolder,
					Accelerator: "CmdOrCtrl+Shift+O",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.PromptOpenFolder() },
				},
				{
					Label:   tr.Menu.OpenRecent,
					Submenu: recentItems,
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.Save,
					Accelerator: "CmdOrCtrl+S",
					Disabled:    !hasTab,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.ActionSaveActive() },
				},
				{
					Label:       tr.Menu.SaveAs,
					Accelerator: "CmdOrCtrl+Shift+S",
					Disabled:    !hasTab,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.PromptSaveAs() },
				},
				{
					Label:    tr.Menu.SaveAll,
					Disabled: !hasTab,
					Click:    func(*mygo.MenuItem, *mygo.Window) { a.ActionSaveAll() },
				},
				{
					Label:   tr.Menu.AutoSave,
					Type:    mygo.MenuItemCheckbox,
					Checked: a.Prefs.AutoSave,
					Click: func(item *mygo.MenuItem, _ *mygo.Window) {
						a.Prefs.AutoSave = item.Checked
						a.SavePreferences()
					},
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.ExportHTML,
					Accelerator: "CmdOrCtrl+E",
					Disabled:    !hasTab,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.PromptExportHTML() },
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.Preferences,
					Accelerator: "CmdOrCtrl+,",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.updateUI(func() { a.PrefsOpen = true })
					},
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.CloseTab,
					Accelerator: "CmdOrCtrl+W",
					Disabled:    !hasTab,
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.updateUI(func() { a.RequestCloseTab(a.Docs.ActiveIndex) })
					},
				},
				{
					Role:  mygo.RoleQuit,
					Label: tr.Menu.Quit,
				},
			},
		},
		{
			Label: tr.Menu.Edit,
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleUndo, Label: tr.Menu.Undo},
				{Role: mygo.RoleRedo, Label: tr.Menu.Redo},
				mygo.Separator(),
				{Role: mygo.RoleCut, Label: tr.Menu.Cut},
				{Role: mygo.RoleCopy, Label: tr.Menu.Copy},
				{Role: mygo.RolePaste, Label: tr.Menu.Paste},
				{Role: mygo.RoleSelectAll, Label: tr.Menu.SelectAll},
				mygo.Separator(),
				{
					Label:       tr.Menu.Find,
					Accelerator: "CmdOrCtrl+F",
					Disabled:    !hasTab,
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.updateUI(func() { a.ActionOpenFind() })
					},
				},
				{
					Label:       tr.Menu.FindInFolder,
					Accelerator: "CmdOrCtrl+Shift+F",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.updateUI(func() {
							a.Prefs.ShowSidebar = true
							a.Prefs.SidebarTab = config.SidebarSearch
						})
					},
				},
			},
		},
		{
			Label: tr.Menu.Paragraph,
			Submenu: []*mygo.MenuItem{
				{Label: tr.Menu.Heading1, Accelerator: "CmdOrCtrl+1", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(1) }) }},
				{Label: tr.Menu.Heading2, Accelerator: "CmdOrCtrl+2", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(2) }) }},
				{Label: tr.Menu.Heading3, Accelerator: "CmdOrCtrl+3", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(3) }) }},
				{Label: tr.Menu.Heading4, Accelerator: "CmdOrCtrl+4", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(4) }) }},
				{Label: tr.Menu.Heading5, Accelerator: "CmdOrCtrl+5", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(5) }) }},
				{Label: tr.Menu.Heading6, Accelerator: "CmdOrCtrl+6", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHeading(6) }) }},
				mygo.Separator(),
				{Label: tr.Menu.PromoteHeading, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionShiftHeading(-1) }) }},
				{Label: tr.Menu.DemoteHeading, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionShiftHeading(1) }) }},
				mygo.Separator(),
				{Label: tr.Menu.Table, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.TableOpen = true }) }},
				{Label: tr.Menu.CodeFence, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatCodeFence() }) }},
				{Label: tr.Menu.QuoteBlock, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatQuote() }) }},
				{Label: tr.Menu.OrderedList, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatOrderedList() }) }},
				{Label: tr.Menu.BulletList, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatBulletList() }) }},
				{Label: tr.Menu.TaskList, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatTaskList() }) }},
				{Label: tr.Menu.HorizontalRule, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionInsertHorizontalRule() }) }},
				{Label: tr.Menu.FrontMatter, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionInsertFrontMatter() }) }},
			},
		},
		{
			Label: tr.Menu.Format,
			Submenu: []*mygo.MenuItem{
				{Label: tr.Menu.Bold, Accelerator: "CmdOrCtrl+B", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatBold() }) }},
				{Label: tr.Menu.Italic, Accelerator: "CmdOrCtrl+I", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatItalic() }) }},
				{Label: tr.Menu.Strikethrough, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatStrike() }) }},
				{Label: tr.Menu.Highlight, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatHighlight() }) }},
				{Label: tr.Menu.InlineCode, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionFormatInlineCode() }) }},
				{Label: tr.Menu.Hyperlink, Accelerator: "CmdOrCtrl+K", Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.openLinkDialog(a.Docs.Active()) }) }},
				mygo.Separator(),
				{Label: tr.Menu.ClearFormat, Disabled: !canEdit, Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionClearFormat() }) }},
			},
		},
		{
			Label: tr.Menu.View,
			Submenu: []*mygo.MenuItem{
				{
					Label:   tr.Menu.LiveMode,
					Type:    mygo.MenuItemRadio,
					Checked: a.Prefs.EditorMode == config.ModeLive,
					Click:   func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionSetMode(config.ModeLive) }) },
				},
				{
					Label:   tr.Menu.SplitMode,
					Type:    mygo.MenuItemRadio,
					Checked: a.Prefs.EditorMode == config.ModeSplit,
					Click:   func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionSetMode(config.ModeSplit) }) },
				},
				{
					Label:       tr.Menu.SourceMode,
					Accelerator: "CmdOrCtrl+/",
					Type:        mygo.MenuItemRadio,
					Checked:     a.Prefs.EditorMode == config.ModeSource,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionSetMode(config.ModeSource) }) },
				},
				{
					Label:   tr.Menu.ReadMode,
					Type:    mygo.MenuItemRadio,
					Checked: a.Prefs.EditorMode == config.ModeRead,
					Click:   func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionSetMode(config.ModeRead) }) },
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.FocusMode,
					Accelerator: "F8",
					Type:        mygo.MenuItemCheckbox,
					Checked:     a.Prefs.FocusMode,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionToggleFocusMode() }) },
				},
				{
					Label:   tr.Menu.TypewriterMode,
					Type:    mygo.MenuItemCheckbox,
					Checked: a.Prefs.TypewriterMode,
					Click:   func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionToggleTypewriterMode() }) },
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.ToggleSidebar,
					Accelerator: "CmdOrCtrl+J",
					Type:        mygo.MenuItemCheckbox,
					Checked:     a.Prefs.ShowSidebar,
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionToggleSidebar() }) },
				},
				{
					Label:   tr.Menu.ToggleTabBar,
					Type:    mygo.MenuItemCheckbox,
					Checked: a.Prefs.ShowTabBar,
					Click: func(item *mygo.MenuItem, _ *mygo.Window) {
						a.updateUI(func() {
							a.Prefs.ShowTabBar = item.Checked
							a.SavePreferences()
						})
					},
				},
				{
					Label:   tr.Menu.ToggleToolbar,
					Type:    mygo.MenuItemCheckbox,
					Checked: a.Prefs.ShowToolbar,
					Click: func(item *mygo.MenuItem, _ *mygo.Window) {
						a.updateUI(func() {
							a.Prefs.ShowToolbar = item.Checked
							a.SavePreferences()
						})
					},
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.ShowGitGraph,
					Accelerator: "CmdOrCtrl+Shift+G",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionShowGitGraphSidebar() }) },
				},
				{
					Label:   tr.Menu.ExpandGitGraph,
					Type:    mygo.MenuItemCheckbox,
					Checked: a.Git.Expanded,
					Click: func(*mygo.MenuItem, *mygo.Window) {
						a.updateUI(func() {
							if a.Git.Expanded {
								a.ActionCloseExpandedGitGraph()
							} else {
								a.ActionExpandGitGraph()
							}
						})
					},
				},
				mygo.Separator(),
				{
					Label:       tr.Menu.CenterWindow,
					Accelerator: "CmdOrCtrl+0",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionCenterWindow() }) },
				},
				{
					Label:       tr.Menu.CommandPalette,
					Accelerator: "CmdOrCtrl+Shift+P",
					Click:       func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.Palette.Open = true }) },
				},
			},
		},
		{
			Label:   tr.Menu.Theme,
			Submenu: themeItems,
		},
		{
			Label: tr.Menu.Help,
			Submenu: []*mygo.MenuItem{
				{
					Label: tr.Menu.MarkdownReference,
					Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.ActionOpenMarkdownGuide() }) },
				},
				mygo.Separator(),
				{
					Label: tr.Menu.About,
					Click: func(*mygo.MenuItem, *mygo.Window) { a.updateUI(func() { a.AboutOpen = true }) },
				},
			},
		},
	})
}
