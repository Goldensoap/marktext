package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
	"github.com/marktext/marktext/internal/workspace"
)

func (a *App) renderModals(c *ui.Context, pal theme.Palette) {
	a.renderCommandPalette(c)
	a.renderPreferencesModal(c, pal)
	a.renderInsertTableModal(c)
	a.renderInsertLinkModal(c)
	a.renderNewEntryModal(c)
	a.renderAboutModal(c, pal)
	a.renderUnsavedAlert(c)
}

func (a *App) renderCommandPalette(c *ui.Context) {
	tr := i18n.T()
	hasTab := a.Docs.Active() != nil
	a.Palette.Label = tr.Menu.CommandPalette
	a.Palette.Placeholder = tr.Editor.CommandPrompt
	a.Palette.EmptyText = tr.Editor.NoMatchingCommand

	items := []command.Item{
		{ID: "new-tab", Title: tr.Menu.NewTab, Keywords: "new tab 新建 标签 文档", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}},
		{ID: "open-file", Title: tr.Menu.OpenFile, Keywords: "open file 打开 文件", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
		{ID: "open-folder", Title: tr.Menu.OpenFolder, Keywords: "open folder 打开 文件夹 目录", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyO}},
		{ID: "save", Title: tr.Menu.Save, Keywords: "save 保存", Disabled: !hasTab, Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
		{ID: "export-html", Title: tr.Menu.ExportHTML, Keywords: "export html 导出", Disabled: !hasTab, Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyE}},
		{ID: "mode-live", Title: tr.Menu.LiveMode, Keywords: "live wysiwyg 实时预览 所见即所得"},
		{ID: "mode-split", Title: tr.Menu.SplitMode, Keywords: "split preview 分屏 预览"},
		{ID: "mode-source", Title: tr.Menu.SourceMode, Keywords: "source code 源码", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeySlash}},
		{ID: "mode-read", Title: tr.Menu.ReadMode, Keywords: "read only 阅读 只读"},
		{ID: "toggle-focus", Title: tr.Menu.FocusMode, Keywords: "focus 专注", Shortcut: command.Shortcut{Key: ui.KeyF8}},
		{ID: "toggle-sidebar", Title: tr.Menu.ToggleSidebar, Keywords: "sidebar 侧边栏", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyJ}},
		{ID: "center-window", Title: tr.Menu.CenterWindow, Keywords: "center window fit 动态 居中 窗口 屏幕", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key0}},
		{ID: "show-outline", Title: tr.Menu.ShowOutline, Keywords: "outline toc 大纲 目录"},
		{ID: "show-git-graph", Title: tr.Menu.ShowGitGraph, Keywords: "git graph history branch commit 图谱 历史 分支 提交", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyG}},
		{ID: "expand-git-graph", Title: tr.Menu.ExpandGitGraph, Keywords: "git graph expand full diff 图谱 展开 差异"},
		{ID: "find-folder", Title: tr.Menu.FindInFolder, Keywords: "search folder 搜索 查找 文件夹", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}},
		{ID: "cycle-theme", Title: tr.Menu.Theme + " · " + theme.Next(a.Prefs.Theme).DisplayName(), Keywords: "theme dark light 主题 深色 浅色"},
		{ID: "lang-zh", Title: "语言：简体中文 (zh-CN)", Keywords: "language chinese 中文 简体"},
		{ID: "lang-en", Title: "Language: English (en)", Keywords: "language english 英文"},
		{ID: "preferences", Title: tr.Menu.Preferences, Keywords: "preferences settings 设置 偏好", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}},
		{ID: "guide", Title: tr.Menu.MarkdownReference, Keywords: "guide help markdown 示例 语法 帮助"},
		{ID: "about", Title: tr.Menu.About, Keywords: "about 关于"},
	}

	chosenID, chosen := command.Palette(c, &a.Palette, items)
	if !chosen {
		return
	}
	switch chosenID {
	case "new-tab":
		a.ActionNewTab()
	case "open-file":
		a.PromptOpenFile()
	case "open-folder":
		a.PromptOpenFolder()
	case "save":
		a.ActionSaveActive()
	case "export-html":
		a.PromptExportHTML()
	case "mode-live":
		a.ActionSetMode(config.ModeLive)
	case "mode-split":
		a.ActionSetMode(config.ModeSplit)
	case "mode-source":
		a.ActionSetMode(config.ModeSource)
	case "mode-read":
		a.ActionSetMode(config.ModeRead)
	case "toggle-focus":
		a.ActionToggleFocusMode()
	case "toggle-sidebar":
		a.ActionToggleSidebar()
	case "center-window":
		a.ActionCenterWindow()
	case "show-outline":
		a.Prefs.ShowSidebar = true
		a.Prefs.SidebarTab = config.SidebarOutline
	case "show-git-graph":
		a.ActionShowGitGraphSidebar()
	case "expand-git-graph":
		a.ActionExpandGitGraph()
	case "find-folder":
		a.Prefs.ShowSidebar = true
		a.Prefs.SidebarTab = config.SidebarSearch
	case "cycle-theme":
		a.ActionCycleTheme()
	case "lang-zh":
		a.ActionSetLanguage(i18n.LocaleZhCN)
	case "lang-en":
		a.ActionSetLanguage(i18n.LocaleEn)
	case "preferences":
		a.PrefsOpen = true
	case "guide":
		a.ActionOpenMarkdownGuide()
	case "about":
		a.AboutOpen = true
	}
}

func (a *App) renderPreferencesModal(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	ui.Modal(c, &a.PrefsOpen, func() {
		ui.Column(c).Width(540).Gap(14).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr.Preferences.Title).FontSize(18).Bold().Grow(1)
				resetBtn := ui.Button(c, tr.Preferences.ResetDefaults)
				if resetBtn.Clicked() {
					def := config.Default()
					def.LastFolder = a.FolderPath
					def.RecentFiles = a.Prefs.RecentFiles
					def.RecentFolders = a.Prefs.RecentFolders
					a.Prefs = def
					a.ActionSetLanguage(def.Language)
				}
			})

			ui.Tabs(c, &a.PrefsTab,
				tr.Preferences.General,
				tr.Preferences.Appearance,
				tr.Preferences.EditorSection,
				tr.Preferences.MarkdownSection,
			)

			switch a.PrefsTab {
			case 0:
				a.renderPrefsGeneral(c)
			case 1:
				a.renderPrefsAppearance(c, pal)
			case 2:
				a.renderPrefsEditor(c)
			case 3:
				a.renderPrefsMarkdown(c)
			}

			ui.Row(c).Justify(ui.End).Children(func() {
				doneBtn := ui.PrimaryButton(c, tr.Preferences.Close)
				if doneBtn.Clicked() {
					a.SavePreferences()
					a.PrefsOpen = false
				}
			})
		})
	})
}

func (a *App) renderPrefsGeneral(c *ui.Context) {
	tr := i18n.T()
	locales := i18n.SupportedLocales()
	labels := make([]string, len(locales))
	currentLabel := locales[0].Label
	for i, opt := range locales {
		labels[i] = opt.Label
		if opt.Code == i18n.CurrentLocale() {
			currentLabel = opt.Label
		}
	}

	ui.Column(c).Gap(10).AlignSelf(ui.Stretch).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.Language).Grow(1)
			sel := ui.Select(c, &currentLabel, labels).Width(180).Label(tr.Preferences.Language)
			if sel.Changed() {
				for _, opt := range locales {
					if opt.Label == currentLabel {
						a.ActionSetLanguage(opt.Code)
						break
					}
				}
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.AutoSave).Grow(1)
			sw := ui.Switch(c, &a.Prefs.AutoSave).Label(tr.Preferences.AutoSave)
			if sw.Changed() {
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.ShowToolbar).Grow(1)
			sw := ui.Switch(c, &a.Prefs.ShowToolbar).Label(tr.Preferences.ShowToolbar)
			if sw.Changed() {
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.ShowStatusBar).Grow(1)
			sw := ui.Switch(c, &a.Prefs.ShowStatusBar).Label(tr.Preferences.ShowStatusBar)
			if sw.Changed() {
				a.SavePreferences()
			}
		})
	})
}

func (a *App) renderPrefsAppearance(c *ui.Context, activePal theme.Palette) {
	tr := i18n.T()
	palettes := theme.All()
	ui.Column(c).Gap(10).AlignSelf(ui.Stretch).Children(func() {
		ui.Text(c, tr.Preferences.Theme).FontSize(13).FontWeight(600).TextColor(toUIColor(activePal.EditorFg))
		ui.Row(c).Gap(10).Wrap().Children(func() {
			for _, p := range palettes {
				candidate := p
				selected := candidate.ID == activePal.ID
				card := ui.Column(c.Key(candidate.ID)).Width(158).Radius(8).Clip().
					Background(toUIColor(candidate.EditorBg)).Cursor(ui.CursorPointer)
				if selected {
					card.Border(2, toUIColor(candidate.Accent))
				} else {
					card.Border(1, toUIColor(candidate.Border))
				}
				card.Children(func() {
					// Mini MarkText window swatch previewing sidebar + editor + prose lines.
					ui.Row(c).Height(54).AlignSelf(ui.Stretch).Children(func() {
						ui.Column(c).Width(36).AlignSelf(ui.Stretch).
							Background(toUIColor(candidate.SidebarBg)).
							BorderWidth(0, 1, 0, 0).BorderColor(toUIColor(candidate.SidebarBorder)).
							Padding(8, 6).Gap(5).Children(func() {
							ui.Box(c).Height(4).Width(18).Radius(2).Background(toUIColor(candidate.Accent))
							ui.Box(c).Height(3).Width(22).Radius(1.5).Background(toUIColor(candidate.SidebarFg.WithAlpha(110)))
							ui.Box(c).Height(3).Width(16).Radius(1.5).Background(toUIColor(candidate.SidebarFg.WithAlpha(80)))
						})
						ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Padding(9, 10).Gap(5).Children(func() {
							ui.Box(c).Height(5).Width(54).Radius(2).Background(toUIColor(candidate.Heading))
							ui.Box(c).Height(3).Width(88).Radius(1.5).Background(toUIColor(candidate.EditorFg.WithAlpha(135)))
							ui.Box(c).Height(3).Width(70).Radius(1.5).Background(toUIColor(candidate.EditorFg.WithAlpha(105)))
							ui.Row(c).Gap(6).Padding(2, 0, 0, 0).Children(func() {
								ui.Box(c).Height(4).Width(24).Radius(2).Background(toUIColor(candidate.Link))
								ui.Box(c).Height(4).Width(34).Radius(2).Background(toUIColor(candidate.CodeBlockBg))
							})
						})
					})
					ui.Row(c).AlignSelf(ui.Stretch).Padding(7, 10).AlignItems(ui.Center).
						Background(toUIColor(candidate.SidebarBg)).
						BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(candidate.SidebarBorder)).Children(func() {
						ui.Text(c, candidate.DisplayName()).FontSize(12).FontWeight(600).SingleLine().Grow(1).
							TextColor(toUIColor(candidate.EditorFg))
						ui.Box(c).Size(8, 8).Radius(4).Background(toUIColor(candidate.Accent))
					})
				})
				if card.Clicked() {
					a.ActionSetTheme(candidate.ID)
				}
			}
		})
	})
}

func (a *App) renderPrefsEditor(c *ui.Context) {
	tr := i18n.T()
	fontSz := float64(a.Prefs.FontSize)
	codeSz := float64(a.Prefs.CodeFontSize)
	lineH := a.Prefs.LineHeight
	tabSz := float64(a.Prefs.TabSize)

	ui.Column(c).Gap(10).AlignSelf(ui.Stretch).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.FontSize).Grow(1)
			in := ui.NumberInput(c, &fontSz, 11, 32, 1).Width(110).Label(tr.Preferences.FontSize)
			if in.Changed() {
				a.Prefs.FontSize = int(fontSz)
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.CodeFontSize).Grow(1)
			in := ui.NumberInput(c, &codeSz, 10, 28, 1).Width(110).Label(tr.Preferences.CodeFontSize)
			if in.Changed() {
				a.Prefs.CodeFontSize = int(codeSz)
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.LineHeight).Grow(1)
			in := ui.NumberInput(c, &lineH, 1.2, 2.4, 0.1).Width(110).Label(tr.Preferences.LineHeight)
			if in.Changed() {
				a.Prefs.LineHeight = lineH
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.TabSize).Grow(1)
			in := ui.NumberInput(c, &tabSz, 2, 8, 1).Width(110).Label(tr.Preferences.TabSize)
			if in.Changed() {
				a.Prefs.TabSize = int(tabSz)
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.WordWrap).Grow(1)
			sw := ui.Switch(c, &a.Prefs.WordWrap).Label(tr.Preferences.WordWrap)
			if sw.Changed() {
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.ShowLineNumbers).Grow(1)
			sw := ui.Switch(c, &a.Prefs.ShowLineNumbers).Label(tr.Preferences.ShowLineNumbers)
			if sw.Changed() {
				a.SavePreferences()
			}
		})
	})
}

func (a *App) renderPrefsMarkdown(c *ui.Context) {
	tr := i18n.T()
	eols := []string{"LF (Unix / macOS)", "CRLF (Windows)"}
	selectedEOL := eols[0]
	if strings.EqualFold(a.Prefs.EndOfLine, config.EOLCRLF) {
		selectedEOL = eols[1]
	}

	markers := []string{"-", "*", "+"}
	selectedMarker := a.Prefs.BulletListMarker

	ui.Column(c).Gap(10).AlignSelf(ui.Stretch).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.EndOfLine).Grow(1)
			sel := ui.Select(c, &selectedEOL, eols).Width(190).Label(tr.Preferences.EndOfLine)
			if sel.Changed() {
				if selectedEOL == eols[1] {
					a.Prefs.EndOfLine = config.EOLCRLF
				} else {
					a.Prefs.EndOfLine = config.EOLLF
				}
				a.Docs.DefaultEOL = a.Prefs.EndOfLine
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.BulletMarker).Grow(1)
			sel := ui.Select(c, &selectedMarker, markers).Width(110).Label(tr.Preferences.BulletMarker)
			if sel.Changed() {
				a.Prefs.BulletListMarker = selectedMarker
				a.SavePreferences()
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, tr.Preferences.TrimTrailingSpace).Grow(1)
			sw := ui.Switch(c, &a.Prefs.EnsureTrailingNewline).Label(tr.Preferences.TrimTrailingSpace)
			if sw.Changed() {
				a.SavePreferences()
			}
		})
	})
}

func (a *App) renderInsertTableModal(c *ui.Context) {
	tr := i18n.T()
	ui.Modal(c, &a.TableOpen, func() {
		ui.Column(c).Width(320).Gap(12).Children(func() {
			ui.Text(c, tr.Dialog.InsertTable).FontSize(16).Bold()
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, tr.Dialog.Rows).Grow(1)
				ui.NumberInput(c, &a.TableRows, 1, 30, 1).Width(110).Label(tr.Dialog.Rows)
			})
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, tr.Dialog.Columns).Grow(1)
				ui.NumberInput(c, &a.TableCols, 1, 12, 1).Width(110).Label(tr.Dialog.Columns)
			})
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				cancelBtn := ui.Button(c, tr.Dialog.Cancel)
				if cancelBtn.Clicked() {
					a.TableOpen = false
				}
				insertBtn := ui.PrimaryButton(c, tr.Dialog.Insert)
				if insertBtn.Clicked() {
					a.ActionInsertTable(int(a.TableRows), int(a.TableCols))
					a.TableOpen = false
				}
			})
		})
	})
}

func (a *App) renderInsertLinkModal(c *ui.Context) {
	tr := i18n.T()
	ui.Modal(c, &a.LinkOpen, func() {
		ui.Column(c).Width(380).Gap(10).Children(func() {
			ui.Text(c, tr.Dialog.InsertLink).FontSize(16).Bold()
			ui.Text(c, tr.Dialog.LinkText).FontSize(12)
			ui.TextInput(c, &a.LinkLabel).Label(tr.Dialog.LinkText)
			ui.Text(c, tr.Dialog.LinkURL).FontSize(12)
			urlIn := ui.TextInput(c, &a.LinkURL).AutoFocus().Placeholder("https://").Label(tr.Dialog.LinkURL)
			submitted := urlIn.Submitted()
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				cancelBtn := ui.Button(c, tr.Dialog.Cancel)
				if cancelBtn.Clicked() {
					a.LinkOpen = false
				}
				okBtn := ui.PrimaryButton(c, tr.Dialog.Insert)
				if okBtn.Clicked() || submitted {
					a.ActionInsertLink(a.LinkLabel, a.LinkURL)
					a.LinkOpen = false
				}
			})
		})
	})
}

func (a *App) renderNewEntryModal(c *ui.Context) {
	tr := i18n.T()
	ui.Modal(c, &a.NewEntryOpen, func() {
		title := tr.Sidebar.NewFile
		prompt := tr.Sidebar.FileNamePrompt
		if a.NewEntryDir {
			title = tr.Sidebar.NewFolder
			prompt = tr.Sidebar.FolderNamePrompt
		}
		ui.Column(c).Width(360).Gap(10).Children(func() {
			ui.Text(c, title).FontSize(16).Bold()
			in := ui.TextInput(c, &a.NewEntryName).AutoFocus().Placeholder(prompt).Label(title)
			submitted := in.Submitted()
			ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
				cancelBtn := ui.Button(c, tr.Sidebar.Cancel)
				if cancelBtn.Clicked() {
					a.NewEntryOpen = false
				}
				createBtn := ui.PrimaryButton(c, tr.Sidebar.Create)
				if createBtn.Clicked() || submitted {
					a.commitNewWorkspaceEntry()
				}
			})
		})
	})
}

func (a *App) commitNewWorkspaceEntry() {
	if a.FolderPath == "" {
		a.NewEntryOpen = false
		return
	}
	if a.NewEntryDir {
		_, err := workspace.CreateSubfolder(a.FolderPath, a.NewEntryName)
		if err != nil {
			a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.SaveError, err.Error()))
			return
		}
		a.ReloadFolderTree()
		a.NewEntryOpen = false
		return
	}
	created, err := workspace.CreateMarkdownFile(a.FolderPath, a.NewEntryName)
	if err != nil {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.SaveError, err.Error()))
		return
	}
	a.ReloadFolderTree()
	_, _ = a.OpenFilePath(created)
	a.NewEntryOpen = false
}

func (a *App) renderAboutModal(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	ui.Modal(c, &a.AboutOpen, func() {
		ui.Column(c).Width(420).Gap(12).Children(func() {
			ui.Text(c, tr.Dialog.AboutTitle).FontSize(18).Bold().TextColor(toUIColor(pal.Heading))
			ui.Text(c, "v0.25.0 · MyGo Native UI").FontSize(12).TextColor(toUIColor(pal.Accent))
			ui.Text(c, tr.Dialog.AboutBody).FontSize(13).LineHeight(1.6)
			ui.Row(c).Justify(ui.End).Children(func() {
				closeBtn := ui.PrimaryButton(c, tr.Preferences.Close)
				if closeBtn.Clicked() {
					a.AboutOpen = false
				}
			})
		})
	})
}

func (a *App) renderUnsavedAlert(c *ui.Context) {
	if !a.UnsavedOpen || a.unsavedTargetIdx < 0 || a.unsavedTargetIdx >= len(a.Docs.Tabs) {
		a.UnsavedOpen = false
		return
	}
	tr := i18n.T()
	target := a.Docs.Tabs[a.unsavedTargetIdx]
	msg := fmt.Sprintf(tr.Dialog.UnsavedMessage, target.Title())

	choice := ui.AlertDialog(c, &a.UnsavedOpen,
		tr.Dialog.UnsavedTitle,
		msg,
		tr.Dialog.Cancel,
		tr.Dialog.DontSave,
		tr.Dialog.Save,
	)

	switch choice {
	case 0, ui.AlertDismissed:
		a.unsavedQuitAfter = false
	case 1:
		idx := a.unsavedTargetIdx
		a.unsavedTargetIdx = -1
		a.Docs.CloseAt(idx)
		a.RefreshWindowChrome()
		if a.unsavedQuitAfter {
			a.continueQuitAfterSave()
		}
	case 2:
		idx := a.unsavedTargetIdx
		a.Docs.ActiveIndex = idx
		if target.FilePath != "" {
			err := a.SaveTabToPath(target, target.FilePath)
			if err == nil {
				a.unsavedTargetIdx = -1
				if a.unsavedQuitAfter {
					a.continueQuitAfterSave()
				} else {
					a.Docs.CloseAt(idx)
					a.RefreshWindowChrome()
				}
			}
		} else {
			a.PromptSaveAs()
		}
	}
}
