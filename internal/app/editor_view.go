package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/document"
	"github.com/marktext/marktext/internal/i18n"
	mdutil "github.com/marktext/marktext/internal/markdown"
	"github.com/marktext/marktext/internal/theme"
)

func (a *App) renderMainWorkspace(c *ui.Context, pal theme.Palette) {
	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).Children(func() {
		if a.Prefs.ShowTabBar {
			a.renderTabBar(c, pal)
		}
		if a.Prefs.ShowToolbar {
			a.renderToolbar(c, pal)
		}
		a.renderEditorSurface(c, pal)
	})
}

func (a *App) renderTabBar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()

	ui.Row(c).AlignSelf(ui.Stretch).Background(toUIColor(pal.TabBarBg)).
		BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).
		Padding(4, 8).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
		var activateIdx = -1
		var closeIdx = -1
		var closeOthersIdx = -1
		var closeSavedReq bool

		for i, tab := range a.Docs.Tabs {
			idx := i
			active := idx == a.Docs.ActiveIndex
			bg := toUIColor(pal.TabBarBg)
			if active {
				bg = toUIColor(pal.TabActiveBg)
			}

			chip := ui.Row(c.Key(tab.ID)).Padding(5, 10).Radius(6).Gap(8).
				Background(bg).AlignItems(ui.Center)
			if active {
				chip.Border(1, toUIColor(pal.Accent))
			} else {
				chip.Border(1, toUIColor(pal.Border))
			}
			if chip.Clicked() {
				activateIdx = idx
			}
			chip.ContextMenu(func(m *ui.Menu) {
				if m.Item(tr.Tabs.Close).Chosen() {
					closeIdx = idx
				}
				if m.Item(tr.Tabs.CloseOthers).Chosen() {
					closeOthersIdx = idx
				}
				if m.Item(tr.Tabs.CloseSaved).Chosen() {
					closeSavedReq = true
				}
			})

			chip.Children(func() {
				if tab.Modified() {
					ui.Text(c, "●").FontSize(11).TextColor(toUIColor(pal.Accent))
				}
				txt := ui.Text(c, tab.Title()).FontSize(13)
				if active {
					txt.Bold()
				}
				closeBtn := ui.Button(c, "×").Padding(1, 5).Label(tr.Tabs.Close + " " + tab.Title())
				if closeBtn.Clicked() {
					closeIdx = idx
				}
			})
		}

		newBtn := ui.Button(c, "+").Padding(4, 10).Tooltip(tr.Menu.NewTab).Label(tr.Menu.NewTab)
		if newBtn.Clicked() {
			a.ActionNewTab()
		}

		if closeIdx >= 0 {
			a.RequestCloseTab(closeIdx)
		} else if closeOthersIdx >= 0 {
			a.Docs.CloseOthers(closeOthersIdx)
			a.RefreshWindowChrome()
		} else if closeSavedReq {
			a.Docs.CloseSaved()
			a.RefreshWindowChrome()
		} else if activateIdx >= 0 {
			a.SelectTab(activateIdx)
		}
	})
}

func (a *App) renderToolbar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	tab := a.Docs.Active()
	hasTab := tab != nil
	isRead := a.Prefs.EditorMode == config.ModeRead
	editDisabled := !hasTab || isRead
	isLive := hasTab && a.Prefs.EditorMode == config.ModeLive

	var fmtState richtext.Formatting
	if isLive {
		fmtState = tab.Rich.Formatting()
	}

	divider := func() {
		ui.Box(c).Width(1).Height(18).Background(toUIColor(pal.Border))
	}

	toolBtn := func(label, tip string, active bool, fn func()) {
		btn := ui.Button(c, label).KeepFocus().Padding(3, 8).Tooltip(tip).Disabled(editDisabled)
		if active {
			btn.Background(toUIColor(pal.AccentSoft))
		}
		if btn.Clicked() {
			fn()
		}
	}

	ui.Row(c).AlignSelf(ui.Stretch).Background(toUIColor(pal.ToolbarBg)).
		BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).
		Padding(5, 10).Gap(5).Wrap().AlignItems(ui.Center).Children(func() {
		newBtn := ui.Button(c, tr.Toolbar.NewTab).Padding(3, 8).Tooltip(tr.Menu.NewTab)
		if newBtn.Clicked() {
			a.ActionNewTab()
		}
		if a.Win != nil {
			openBtn := ui.Button(c, tr.Toolbar.OpenFile).Padding(3, 8).Tooltip(tr.Menu.OpenFile)
			if openBtn.Clicked() {
				a.PromptOpenFile()
			}
			saveBtn := ui.Button(c, tr.Toolbar.Save).Padding(3, 8).Disabled(!hasTab).Tooltip(tr.Menu.Save)
			if saveBtn.Clicked() {
				a.ActionSaveActive()
			}
		}

		divider()

		// Heading quick picker.
		headingOptions := []string{
			tr.Menu.Paragraph,
			"H1 · " + tr.Menu.Heading1,
			"H2 · " + tr.Menu.Heading2,
			"H3 · " + tr.Menu.Heading3,
			"H4 · " + tr.Menu.Heading4,
			"H5 · " + tr.Menu.Heading5,
			"H6 · " + tr.Menu.Heading6,
		}
		selectedHeading := headingOptions[0]
		if isLive && fmtState.Paragraph.Heading >= 1 && fmtState.Paragraph.Heading <= 6 {
			selectedHeading = headingOptions[fmtState.Paragraph.Heading]
		}
		sel := ui.Select(c, &selectedHeading, headingOptions).KeepFocus().Width(125).
			Disabled(editDisabled).Label(tr.Toolbar.Heading)
		if sel.Changed() {
			for lvl, opt := range headingOptions {
				if opt == selectedHeading {
					a.ActionFormatHeading(lvl)
					break
				}
			}
		}

		toolBtn("B", tr.Menu.Bold, isLive && fmtState.Bold == richtext.FormatOn, a.ActionFormatBold)
		toolBtn("I", tr.Menu.Italic, isLive && fmtState.Italic == richtext.FormatOn, a.ActionFormatItalic)
		toolBtn("S", tr.Menu.Strikethrough, isLive && fmtState.Strikethrough == richtext.FormatOn, a.ActionFormatStrike)
		toolBtn("`<>`", tr.Menu.InlineCode, isLive && fmtState.Code == richtext.FormatOn, a.ActionFormatInlineCode)
		toolBtn("{ }", tr.Menu.CodeFence, isLive && fmtState.Paragraph.CodeBlock, a.ActionFormatCodeFence)
		toolBtn("❝", tr.Menu.QuoteBlock, isLive && fmtState.Paragraph.Quote, a.ActionFormatQuote)
		toolBtn("• "+tr.Toolbar.BulletList, tr.Menu.BulletList, isLive && fmtState.Paragraph.List == richtext.Bullets, a.ActionFormatBulletList)
		toolBtn("1. "+tr.Toolbar.OrderedList, tr.Menu.OrderedList, isLive && fmtState.Paragraph.List == richtext.Numbers, a.ActionFormatOrderedList)
		toolBtn("☑ "+tr.Toolbar.TaskList, tr.Menu.TaskList, isLive && fmtState.Paragraph.List == richtext.Tasks, a.ActionFormatTaskList)

		tableBtn := ui.Button(c, tr.Toolbar.Table).KeepFocus().Padding(3, 8).Disabled(editDisabled).Tooltip(tr.Menu.Table)
		if tableBtn.Clicked() {
			a.TableOpen = true
		}

		linkBtn := ui.Button(c, tr.Toolbar.Link).KeepFocus().Padding(3, 8).Disabled(editDisabled).Tooltip(tr.Menu.Hyperlink)
		if linkBtn.Clicked() {
			a.openLinkDialog(tab)
		}

		toolBtn("—", tr.Menu.HorizontalRule, false, a.ActionInsertHorizontalRule)

		divider()

		findBtn := ui.Button(c, tr.Toolbar.Find).Padding(3, 8).Disabled(!hasTab).Tooltip(tr.Menu.Find)
		if findBtn.Clicked() {
			a.ActionOpenFind()
		}

		ui.Box(c).Grow(1)

		modeIdx := modeToIndex(a.Prefs.EditorMode)
		modeSeg := ui.Segmented(c, &modeIdx,
			tr.Toolbar.LiveMode,
			tr.Toolbar.SplitMode,
			tr.Toolbar.SourceMode,
			tr.Toolbar.ReadMode,
		).Label(tr.Menu.View)
		if modeSeg.Changed() {
			a.ActionSetMode(indexToMode(modeIdx))
		}

		prefBtn := ui.Button(c, tr.Toolbar.Preferences).Padding(3, 9).Tooltip(tr.Menu.Preferences)
		if prefBtn.Clicked() {
			a.PrefsOpen = true
		}
	})
}

func (a *App) renderEditorSurface(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	tab := a.Docs.Active()
	if tab == nil {
		a.renderEmptyTabState(c, pal)
		return
	}

	switch a.Prefs.EditorMode {
	case config.ModeSplit:
		a.configureSourceEditorState(tab)
		a.configureMarkdownPreview(tab, pal)
		ui.SplitPercent(c, &a.SplitPercent, func() {
			ui.Column(c).Fill().Children(func() {
				editor.View(c.Key(tab.ID), tab.Source).Grow(1).AlignSelf(ui.Stretch)
				if tab.HasUnrecordedSourceChanges() {
					tab.RecordSourceChanges()
					a.RefreshWindowChrome()
				}
			})
		}, func() {
			ui.Scroll(c).TrackScroll(&a.previewScrl).Fill().Padding(20, 28).
				Background(toUIColor(pal.EditorBg)).Children(func() {
				markdown.View(c.Key(tab.ID), tab.Source.Buffer.String(), &tab.Preview)
			})
		}).SplitReset(50).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)

	case config.ModeSource:
		a.configureSourceEditorState(tab)
		ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			editor.View(c.Key(tab.ID), tab.Source).Grow(1).AlignSelf(ui.Stretch)
			if tab.HasUnrecordedSourceChanges() {
				tab.RecordSourceChanges()
				a.RefreshWindowChrome()
			}
		})

	case config.ModeRead:
		a.configureMarkdownPreview(tab, pal)
		ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 14).Background(toUIColor(pal.AccentSoft)).Children(func() {
				ui.Text(c, tr.Editor.ReadOnlyBanner).FontSize(12).TextColor(toUIColor(pal.EditorFg))
			})
			ui.Scroll(c).TrackScroll(&a.previewScrl).Grow(1).MinHeight(0).Padding(24, 36).Children(func() {
				container := ui.Column(c).AlignSelf(ui.Stretch)
				if a.Prefs.FocusMode {
					container.MaxWidth(760).AlignSelf(ui.Center)
				}
				container.Children(func() {
					markdown.View(c.Key(tab.ID), tab.Markdown(), &tab.Preview)
				})
			})
		})

	default:
		// ModeLive: Native GPU WYSIWYG Markdown editor (ui/richtext).
		vPad := float32(18)
		if a.Prefs.TypewriterMode {
			vPad = 72
		}
		ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Padding(vPad, 24).
			Background(toUIColor(pal.EditorBg)).Children(func() {
			holder := ui.Column(c).Grow(1).MinHeight(0)
			if a.Prefs.FocusMode {
				holder.Width(820).MaxWidth(820).AlignSelf(ui.Center)
			} else {
				holder.AlignSelf(ui.Stretch)
			}
			holder.Children(func() {
				ed := richtext.EditorBase(c.Key(tab.ID), tab.Rich, richtext.EditorOptions{
					Label:       tab.Title(),
					Placeholder: tr.Editor.Placeholder,
					Font: ui.Font{
						Size:       float32(a.Prefs.FontSize),
						LineHeight: float32(a.Prefs.LineHeight),
					},
					OnLinkCommand: func() {
						a.openLinkDialog(tab)
					},
					Theme: buildRichTextTheme(pal),
				}).Grow(1).AlignSelf(ui.Stretch).Padding(12, 16)
				if ed.Changed() {
					tab.MarkRichEdited()
					a.RefreshWindowChrome()
				}
			})
		})
	}
}

func (a *App) renderEmptyTabState(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).
		Center().Padding(32).Gap(16).Background(toUIColor(pal.EditorBg)).Children(func() {
		ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(20).Bold().TextColor(toUIColor(pal.Heading))
		ui.Text(c, tr.Editor.EmptyStateHint).FontSize(13).TextColor(toUIColor(pal.EditorMuted))

		ui.Row(c).Gap(10).Wrap().Justify(ui.Center).Children(func() {
			createBtn := ui.PrimaryButton(c, tr.Menu.NewTab).Padding(6, 16)
			if createBtn.Clicked() {
				a.ActionNewTab()
			}
			if a.Win != nil {
				openFileBtn := ui.Button(c, tr.Menu.OpenFile).Padding(6, 14)
				if openFileBtn.Clicked() {
					a.PromptOpenFile()
				}
				openDirBtn := ui.Button(c, tr.Menu.OpenFolder).Padding(6, 14)
				if openDirBtn.Clicked() {
					a.PromptOpenFolder()
				}
			}
			guideBtn := ui.Button(c, tr.Menu.MarkdownReference).Padding(6, 14)
			if guideBtn.Clicked() {
				a.ActionOpenMarkdownGuide()
			}
		})

		if len(a.Prefs.RecentFiles) > 0 {
			ui.Column(c).Width(420).MaxWidth(460).Padding(14, 16).Radius(8).Gap(6).
				Background(toUIColor(pal.SidebarBg)).Border(1, toUIColor(pal.Border)).Children(func() {
				ui.Text(c, tr.Menu.OpenRecent).FontSize(12).Bold().TextColor(toUIColor(pal.EditorMuted))
				limit := min(5, len(a.Prefs.RecentFiles))
				var openRecent string
				for i := range limit {
					recentPath := a.Prefs.RecentFiles[i]
					row := ui.Row(c.Key(recentPath)).Padding(4, 8).Radius(4).AlignSelf(ui.Stretch)
					if row.Clicked() {
						openRecent = recentPath
					}
					row.Children(func() {
						ui.Text(c, recentPath).FontSize(12).TextColor(toUIColor(pal.Link))
					})
				}
				if openRecent != "" {
					_, _ = a.OpenFilePath(openRecent)
				}
			})
		}
	})
}

func (a *App) renderStatusBar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	tab := a.Docs.Active()

	langLabel := "简体中文"
	if i18n.CurrentLocale() == i18n.LocaleEn {
		langLabel = "English"
	}

	if tab == nil {
		ui.Row(c).AlignSelf(ui.Stretch).Background(toUIColor(pal.StatusBarBg)).
			BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.Border)).
			Padding(4, 12).Gap(14).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
			ui.Box(c).Grow(1)
			themeBtn := ui.Button(c, pal.DisplayName()).Padding(1, 7).Tooltip(tr.Menu.Theme)
			if themeBtn.Clicked() {
				a.ActionCycleTheme()
			}
			ui.Text(c, tr.Status.UTF8).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, langLabel).FontSize(12).Bold().TextColor(toUIColor(pal.Accent))
		})
		return
	}

	mdText := tab.Markdown()
	stats := mdutil.ComputeStats(mdText)

	pos := tab.Source.CursorPos()
	lineCol := fmt.Sprintf(tr.Status.LineCol, pos.Line+1, pos.Col+1)

	saveLabel := tr.Status.Saved
	if tab.Modified() {
		saveLabel = tr.Status.Modified
	} else if a.Prefs.AutoSave {
		saveLabel = tr.Status.AutoSaveOn
	}

	ui.Row(c).AlignSelf(ui.Stretch).Background(toUIColor(pal.StatusBarBg)).
		BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.Border)).
		Padding(4, 12).Gap(14).AlignItems(ui.Center).Children(func() {
		if a.Prefs.EditorMode == config.ModeSource || a.Prefs.EditorMode == config.ModeSplit {
			ui.Text(c, lineCol).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		}
		ui.Text(c, fmt.Sprintf(tr.Status.Words, stats.Words)).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		ui.Text(c, fmt.Sprintf(tr.Status.Characters, stats.Characters)).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		ui.Text(c, fmt.Sprintf(tr.Status.Paragraphs, stats.Paragraphs)).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		if stats.ReadingTimeMinutes > 0 {
			ui.Text(c, fmt.Sprintf(tr.Status.ReadingTime, stats.ReadingTimeMinutes)).
				FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		}

		ui.Box(c).Grow(1)

		ui.Text(c, saveLabel).FontSize(12).TextColor(toUIColor(pal.EditorMuted))

		themeBtn := ui.Button(c, pal.DisplayName()).Padding(1, 7).Tooltip(tr.Menu.Theme)
		if themeBtn.Clicked() {
			a.ActionCycleTheme()
		}

		ui.Text(c, tr.Status.UTF8).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		ui.Text(c, langLabel).FontSize(12).Bold().TextColor(toUIColor(pal.Accent))
	})
}

func (a *App) configureSourceEditorState(tab *document.Tab) {
	tab.Source.Font = ui.Font{Size: float32(a.Prefs.CodeFontSize)}
	tab.Source.LineHeight = float32(a.Prefs.LineHeight)
	tab.Source.TabSize = a.Prefs.TabSize
	tab.Source.SoftWrap = a.Prefs.WordWrap
	if a.Prefs.ShowLineNumbers {
		tab.Source.LineNumbers = editor.LineNumbersOn
	} else {
		tab.Source.LineNumbers = editor.LineNumbersOff
	}
	tab.Source.Placeholder = i18n.T().Editor.Placeholder
	tab.Source.Label = tab.Title()
}

func (a *App) configureMarkdownPreview(tab *document.Tab, pal theme.Palette) {
	tab.Preview.Theme = buildMarkdownViewTheme(pal, a.Prefs)
	if a.Prefs.EditorMode == config.ModeRead {
		tab.Preview.OnTask = nil
	} else {
		tab.Preview.OnTask = func(line int, checked bool) {
			document.ToggleTaskLine(tab, line, checked)
			a.RefreshWindowChrome()
		}
	}
}

func (a *App) openLinkDialog(tab *document.Tab) {
	if tab == nil {
		return
	}
	a.LinkLabel = ""
	a.LinkURL = "https://"
	if a.Prefs.EditorMode == config.ModeLive {
		f := tab.Rich.Formatting()
		if f.Link != "" {
			a.LinkURL = f.Link
		}
	} else {
		a.LinkLabel = tab.Source.SelectedText()
	}
	a.LinkOpen = true
}

func modeToIndex(mode string) int {
	switch mode {
	case config.ModeSplit:
		return 1
	case config.ModeSource:
		return 2
	case config.ModeRead:
		return 3
	default:
		return 0
	}
}

func indexToMode(idx int) string {
	switch idx {
	case 1:
		return config.ModeSplit
	case 2:
		return config.ModeSource
	case 3:
		return config.ModeRead
	default:
		return config.ModeLive
	}
}
