package app

import (
	"fmt"
	"path/filepath"
	"strings"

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

const (
	editorAreaTargetWidth = 760
	focusModeTargetWidth  = 680
	minEditorSidePad      = 56
)

func (a *App) renderMainWorkspace(c *ui.Context, pal theme.Palette) {
	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).Children(func() {
		a.renderTitleBar(c, pal)
		if a.Prefs.ShowTabBar && len(a.Docs.Tabs) > 0 {
			a.renderTabBar(c, pal)
		}
		if a.Git.Expanded {
			a.renderMainGitGraph(c, pal)
		} else {
			a.renderEditorSurface(c, pal)
		}
	})
}

func (a *App) renderTitleBar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	bar := c.TitleBar()
	barHeight := max(bar.Height, float32(titleBarHeightDIP))
	tab := a.Docs.Active()

	var leftPad float32 = 10
	if !a.Prefs.ShowSidebar && bar.Left > 0 {
		leftPad = bar.Left + 8
	}
	rightPad := max(bar.Right+8, float32(12))

	ui.Row(c).Height(barHeight).AlignSelf(ui.Stretch).Background(toUIColor(pal.EditorBg)).
		Padding(0, rightPad, 0, leftPad).AlignItems(ui.Center).DragWindow().Children(func() {
		// Left cluster: menu & sidebar toggle when sidebar is hidden.
		ui.Row(c).Width(140).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
			if !a.Prefs.ShowSidebar {
				if bar.Left == 0 {
					a.renderAppMenuButton(c, pal)
				}
				toggleBtn := ui.ButtonBase(c).Size(24, 24).Radius(4).Center().
					Tooltip(tr.Menu.ToggleSidebar).Label(tr.Menu.ToggleSidebar).Cursor(ui.CursorPointer)
				if toggleBtn.Hovered() {
					toggleBtn.Background(toUIColor(pal.SidebarHover))
				}
				toggleBtn.Children(func() {
					ui.Icon(c, iconSidebarPanel).Size(15, 15).TextColor(toUIColor(pal.Icon))
				})
				if toggleBtn.Clicked() {
					a.ActionToggleSidebar()
				}
			}
		})

		// Centered quiet document title with subtle unsaved dot, matching
		// MarkText's frameless title bar.
		ui.Row(c).Grow(1).MinWidth(0).Justify(ui.Center).AlignItems(ui.Center).Gap(6).DragWindow().Children(func() {
			if a.Git.Expanded {
				gitTitle := tr.GitGraph.Title
				if a.Git.Snapshot != nil && a.Git.Snapshot.RepoName != "" {
					gitTitle = a.Git.Snapshot.RepoName + " · " + tr.GitGraph.Title
				}
				titleCol := toUIColor(pal.EditorMuted)
				if c.WindowActive() {
					titleCol = toUIColor(pal.EditorFg.WithAlpha(210))
				}
				ui.Text(c, gitTitle).FontSize(13).SingleLine().TextColor(titleCol)
				return
			}
			if tab == nil {
				ui.Text(c, tr.AppName).FontSize(13).SingleLine().TextColor(toUIColor(pal.EditorMuted))
				return
			}
			if tab.Modified() {
				ui.Box(c).Size(6, 6).Radius(3).Background(toUIColor(pal.Accent))
			}
			titleCol := toUIColor(pal.EditorMuted)
			if c.WindowActive() {
				titleCol = toUIColor(pal.EditorFg.WithAlpha(210))
			}
			ui.Text(c, tab.Title()).FontSize(13).SingleLine().TextColor(titleCol)
		})

		// Right cluster: MarkText's compact word counter pill (e.g. "W 79" / "79 字")
		// opening the floating Document Statistics & View Mode popover.
		ui.Row(c).Width(140).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Gap(4).Children(func() {
			if tab == nil || a.Git.Expanded {
				return
			}
			stats := mdutil.ComputeStats(tab.Markdown())
			counterText := fmt.Sprintf(tr.Status.WordCounterCompact, stats.Words)

			statBtn := ui.ButtonBase(c).Padding(3, 8).Radius(5).
				Tooltip(tr.Status.StatisticsTitle).Label(tr.Status.StatisticsTitle).
				Cursor(ui.CursorPointer)
			if a.StatsPopoverOpen || statBtn.Hovered() {
				statBtn.Background(toUIColor(pal.SidebarHover))
			}
			counterCol := toUIColor(pal.EditorMuted)
			if a.StatsPopoverOpen || statBtn.Hovered() {
				counterCol = toUIColor(pal.EditorFg)
			}
			statBtn.Children(func() {
				ui.Text(c, counterText).FontSize(12).SingleLine().
					FontFeatures("tnum").TextColor(counterCol)
			})
			if statBtn.Clicked() {
				a.StatsPopoverOpen = !a.StatsPopoverOpen
			}

			a.renderStatisticsPopover(c, statBtn, pal, tab, stats)
		})
	})
}

func (a *App) renderStatisticsPopover(c *ui.Context, anchor ui.Element, pal theme.Palette, tab *document.Tab, stats mdutil.Stats) {
	if !a.StatsPopoverOpen {
		return
	}
	tr := i18n.T()
	ui.PopoverBase(c, anchor, &a.StatsPopoverOpen, func(panel ui.Element) {
		panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd).
			Margin(6, 0, 0, 0).Width(296).Padding(14, 16).Radius(10).
			Background(toUIColor(pal.FloatBg)).
			Border(1, toUIColor(pal.FloatBorder)).
			Shadow(0, 8, 28, 0, toUIColor(pal.FloatShadow))

		metricRow := func(label string, value string) {
			ui.Row(c).AlignSelf(ui.Stretch).Height(26).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).Grow(1)
				ui.Text(c, value).FontSize(12).FontWeight(600).FontFeatures("tnum").
					TextColor(toUIColor(pal.EditorFg))
			})
		}

		ui.Column(c).AlignSelf(ui.Stretch).Gap(4).Children(func() {
			ui.Text(c, tr.Status.StatisticsTitle).FontSize(11).FontWeight(600).
				TextColor(toUIColor(pal.EditorMuted)).Padding(0, 0, 4, 0)

			metricLabel := func(tmpl string) string {
				return strings.TrimSpace(strings.ReplaceAll(tmpl, "%d", ""))
			}
			metricRow(metricLabel(tr.Status.Words), fmt.Sprintf("%d", stats.Words))
			metricRow(metricLabel(tr.Status.Characters), fmt.Sprintf("%d", stats.Characters))
			metricRow(metricLabel(tr.Status.Paragraphs), fmt.Sprintf("%d", stats.Paragraphs))
			if stats.ReadingTimeMinutes > 0 {
				metricRow(tr.Menu.ReadMode, fmt.Sprintf(tr.Status.ReadingTime, stats.ReadingTimeMinutes))
			}

			saveLabel := tr.Status.Saved
			if tab.Modified() {
				saveLabel = tr.Status.Modified
			} else if a.Prefs.AutoSave {
				saveLabel = tr.Status.AutoSaveOn
			}
			metricRow(tr.Menu.File, saveLabel)

			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Margin(8, 0).Background(toUIColor(pal.Border))

			ui.Text(c, tr.Status.ViewSection).FontSize(11).FontWeight(600).
				TextColor(toUIColor(pal.EditorMuted)).Padding(0, 0, 4, 0)

			ui.Row(c).AlignSelf(ui.Stretch).Padding(3).Radius(6).Gap(2).
				Background(toUIColor(pal.SidebarBg)).
				Border(1, toUIColor(pal.Border)).Children(func() {
				modes := []struct {
					mode  string
					label string
				}{
					{config.ModeLive, tr.Toolbar.LiveMode},
					{config.ModeSplit, tr.Toolbar.SplitMode},
					{config.ModeSource, tr.Toolbar.SourceMode},
					{config.ModeRead, tr.Toolbar.ReadMode},
				}
				for _, opt := range modes {
					candidate := opt
					active := a.Prefs.EditorMode == candidate.mode
					segBtn := ui.ButtonBase(c.Key(candidate.mode)).Grow(1).Padding(5, 6).Radius(4).Center().
						Label(candidate.label).Cursor(ui.CursorPointer)
					if active {
						segBtn.Background(toUIColor(pal.AccentSoft))
					} else if segBtn.Hovered() {
						segBtn.Background(toUIColor(pal.SidebarHover))
					}
					fg := toUIColor(pal.EditorMuted)
					if active {
						fg = toUIColor(pal.Accent)
					} else if segBtn.Hovered() {
						fg = toUIColor(pal.EditorFg)
					}
					segBtn.Children(func() {
						txt := ui.Text(c, candidate.label).FontSize(12).SingleLine().TextColor(fg)
						if active {
							txt.FontWeight(600)
						}
					})
					if segBtn.Clicked() {
						a.ActionSetMode(candidate.mode)
					}
				}
			})

			ui.Row(c).AlignSelf(ui.Stretch).Padding(8, 0, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr.Menu.FocusMode).FontSize(12).TextColor(toUIColor(pal.EditorFg)).Grow(1)
				sw := ui.Switch(c, &a.Prefs.FocusMode).Label(tr.Menu.FocusMode)
				if sw.Changed() {
					a.SavePreferences()
					a.RefreshWindowChrome()
				}
			})

			ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 0, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr.Menu.TypewriterMode).FontSize(12).TextColor(toUIColor(pal.EditorFg)).Grow(1)
				sw := ui.Switch(c, &a.Prefs.TypewriterMode).Label(tr.Menu.TypewriterMode)
				if sw.Changed() {
					a.SavePreferences()
					a.RefreshWindowChrome()
				}
			})

			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Margin(8, 0).Background(toUIColor(pal.Border))

			langLabel := "简体中文"
			if i18n.CurrentLocale() == i18n.LocaleEn {
				langLabel = "English"
			}
			ui.Row(c).AlignSelf(ui.Stretch).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, pal.DisplayName()).FontSize(11).TextColor(toUIColor(pal.EditorMuted)).Grow(1)
				ui.Text(c, tr.Status.UTF8).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
				ui.Text(c, "·").FontSize(11).TextColor(toUIColor(pal.EditorMuted))
				ui.Text(c, langLabel).FontSize(11).FontWeight(600).TextColor(toUIColor(pal.Accent))
			})
		})
	})
}

func (a *App) renderAppMenuButton(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	btn := ui.ButtonBase(c).Size(26, 26).Radius(5).Center().
		Tooltip(tr.Menu.AppMenu).Label(tr.Menu.AppMenu).Cursor(ui.CursorPointer)
	if btn.Hovered() {
		btn.Background(toUIColor(pal.SidebarHover))
	}
	btn.Children(func() {
		ui.Icon(c, iconMenu).Size(15, 15).TextColor(toUIColor(pal.Icon))
	})
	btn.PopoverMenuButton(func(m *ui.Menu) {
		a.populateInWindowMenu(m)
	}, ui.PopoverMenuButtonOptions{
		Panel: func(panel ui.Element) {
			panel.Background(toUIColor(pal.FloatBg)).
				Border(1, toUIColor(pal.FloatBorder)).
				Radius(8).
				NoShadow().
				Shadow(0, 8, 24, 0, toUIColor(pal.FloatShadow))
		},
	})
}

func (a *App) populateInWindowMenu(m *ui.Menu) {
	tr := i18n.T()
	hasTab := a.Docs.Active() != nil
	canEdit := hasTab && a.Prefs.EditorMode != config.ModeRead

	m.Submenu(tr.Menu.File, func(sub *ui.Menu) {
		if sub.Item(tr.Menu.NewTab).Shortcut(ui.Cmd, ui.KeyN).Chosen() {
			a.ActionNewTab()
		}
		if sub.Item(tr.Menu.OpenFile).Shortcut(ui.Cmd, ui.KeyO).Chosen() {
			a.PromptOpenFile()
		}
		if sub.Item(tr.Menu.OpenFolder).Shortcut(ui.Cmd|ui.Shift, ui.KeyO).Chosen() {
			a.PromptOpenFolder()
		}
		sub.Separator()
		if sub.Item(tr.Menu.Save).Shortcut(ui.Cmd, ui.KeyS).Disabled(!hasTab).Chosen() {
			a.ActionSaveActive()
		}
		if sub.Item(tr.Menu.SaveAs).Shortcut(ui.Cmd|ui.Shift, ui.KeyS).Disabled(!hasTab).Chosen() {
			a.PromptSaveAs()
		}
		if sub.Item(tr.Menu.ExportHTML).Shortcut(ui.Cmd, ui.KeyE).Disabled(!hasTab).Chosen() {
			a.PromptExportHTML()
		}
		sub.Separator()
		if sub.Item(tr.Menu.Preferences).Shortcut(ui.Cmd, ui.KeyComma).Chosen() {
			a.PrefsOpen = true
		}
		sub.Separator()
		if sub.Item(tr.Menu.CloseTab).Shortcut(ui.Cmd, ui.KeyW).Disabled(!hasTab).Chosen() {
			a.RequestCloseTab(a.Docs.ActiveIndex)
		}
	})

	m.Submenu(tr.Menu.Edit, func(sub *ui.Menu) {
		if sub.Item(tr.Menu.Find).Shortcut(ui.Cmd, ui.KeyF).Disabled(!hasTab).Chosen() {
			a.ActionOpenFind()
		}
		if sub.Item(tr.Menu.FindInFolder).Shortcut(ui.Cmd|ui.Shift, ui.KeyF).Chosen() {
			a.Prefs.ShowSidebar = true
			a.Prefs.SidebarTab = config.SidebarSearch
		}
	})

	m.Submenu(tr.Menu.Paragraph, func(sub *ui.Menu) {
		headings := []string{
			tr.Menu.Heading1, tr.Menu.Heading2, tr.Menu.Heading3,
			tr.Menu.Heading4, tr.Menu.Heading5, tr.Menu.Heading6,
		}
		for i, lbl := range headings {
			lvl := i + 1
			if sub.Item(lbl).Disabled(!canEdit).Chosen() {
				a.ActionFormatHeading(lvl)
			}
		}
		sub.Separator()
		if sub.Item(tr.Menu.Table).Disabled(!canEdit).Chosen() {
			a.TableOpen = true
		}
		if sub.Item(tr.Menu.CodeFence).Disabled(!canEdit).Chosen() {
			a.ActionFormatCodeFence()
		}
		if sub.Item(tr.Menu.QuoteBlock).Disabled(!canEdit).Chosen() {
			a.ActionFormatQuote()
		}
		if sub.Item(tr.Menu.BulletList).Disabled(!canEdit).Chosen() {
			a.ActionFormatBulletList()
		}
		if sub.Item(tr.Menu.OrderedList).Disabled(!canEdit).Chosen() {
			a.ActionFormatOrderedList()
		}
		if sub.Item(tr.Menu.TaskList).Disabled(!canEdit).Chosen() {
			a.ActionFormatTaskList()
		}
		if sub.Item(tr.Menu.HorizontalRule).Disabled(!canEdit).Chosen() {
			a.ActionInsertHorizontalRule()
		}
	})

	m.Submenu(tr.Menu.Format, func(sub *ui.Menu) {
		if sub.Item(tr.Menu.Bold).Shortcut(ui.Cmd, ui.KeyB).Disabled(!canEdit).Chosen() {
			a.ActionFormatBold()
		}
		if sub.Item(tr.Menu.Italic).Shortcut(ui.Cmd, ui.KeyI).Disabled(!canEdit).Chosen() {
			a.ActionFormatItalic()
		}
		if sub.Item(tr.Menu.Strikethrough).Disabled(!canEdit).Chosen() {
			a.ActionFormatStrike()
		}
		if sub.Item(tr.Menu.InlineCode).Disabled(!canEdit).Chosen() {
			a.ActionFormatInlineCode()
		}
		if sub.Item(tr.Menu.Hyperlink).Shortcut(ui.Cmd, ui.KeyK).Disabled(!canEdit).Chosen() {
			a.openLinkDialog(a.Docs.Active())
		}
		sub.Separator()
		if sub.Item(tr.Menu.ClearFormat).Disabled(!canEdit).Chosen() {
			a.ActionClearFormat()
		}
	})

	m.Submenu(tr.Menu.View, func(sub *ui.Menu) {
		if sub.Item(tr.Menu.LiveMode).Radio(a.Prefs.EditorMode == config.ModeLive).Chosen() {
			a.ActionSetMode(config.ModeLive)
		}
		if sub.Item(tr.Menu.SplitMode).Radio(a.Prefs.EditorMode == config.ModeSplit).Chosen() {
			a.ActionSetMode(config.ModeSplit)
		}
		if sub.Item(tr.Menu.SourceMode).Radio(a.Prefs.EditorMode == config.ModeSource).Shortcut(ui.Cmd, ui.KeySlash).Chosen() {
			a.ActionSetMode(config.ModeSource)
		}
		if sub.Item(tr.Menu.ReadMode).Radio(a.Prefs.EditorMode == config.ModeRead).Chosen() {
			a.ActionSetMode(config.ModeRead)
		}
		sub.Separator()
		if sub.Item(tr.Menu.FocusMode).Checked(a.Prefs.FocusMode).Shortcut(0, ui.KeyF8).Chosen() {
			a.ActionToggleFocusMode()
		}
		if sub.Item(tr.Menu.TypewriterMode).Checked(a.Prefs.TypewriterMode).Chosen() {
			a.ActionToggleTypewriterMode()
		}
		sub.Separator()
		if sub.Item(tr.Menu.ToggleSidebar).Checked(a.Prefs.ShowSidebar).Shortcut(ui.Cmd, ui.KeyJ).Chosen() {
			a.ActionToggleSidebar()
		}
		if sub.Item(tr.Menu.ToggleTabBar).Checked(a.Prefs.ShowTabBar).Chosen() {
			a.Prefs.ShowTabBar = !a.Prefs.ShowTabBar
			a.SavePreferences()
		}
		if sub.Item(tr.Menu.ToggleToolbar).Checked(a.Prefs.ShowToolbar).Chosen() {
			a.Prefs.ShowToolbar = !a.Prefs.ShowToolbar
			a.SavePreferences()
		}
		sub.Separator()
		if sub.Item(tr.Menu.ShowGitGraph).Shortcut(ui.Cmd|ui.Shift, ui.KeyG).Chosen() {
			a.ActionShowGitGraphSidebar()
		}
		if sub.Item(tr.Menu.ExpandGitGraph).Checked(a.Git.Expanded).Chosen() {
			if a.Git.Expanded {
				a.ActionCloseExpandedGitGraph()
			} else {
				a.ActionExpandGitGraph()
			}
		}
		sub.Separator()
		if sub.Item(tr.Menu.CommandPalette).Shortcut(ui.Cmd|ui.Shift, ui.KeyP).Chosen() {
			a.Palette.Open = true
		}
	})

	m.Submenu(tr.Menu.Theme, func(sub *ui.Menu) {
		for _, p := range theme.All() {
			candidate := p
			if sub.Item(candidate.DisplayName()).Radio(a.Prefs.Theme == candidate.ID).Chosen() {
				a.ActionSetTheme(candidate.ID)
			}
		}
	})

	m.Submenu(tr.Menu.Help, func(sub *ui.Menu) {
		if sub.Item(tr.Menu.MarkdownReference).Chosen() {
			a.ActionOpenMarkdownGuide()
		}
		sub.Separator()
		if sub.Item(tr.Menu.About).Chosen() {
			a.AboutOpen = true
		}
	})
}

func (a *App) renderTabBar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()

	// Flat 30px tab strip mirroring upstream MarkText tabs.vue with a 2px
	// bottom accent indicator under the active tab.
	ui.Row(c).Height(30).AlignSelf(ui.Stretch).Background(toUIColor(pal.TabBarBg)).
		BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).
		AlignItems(ui.Stretch).Clip().Children(func() {
		var activateIdx = -1
		var closeIdx = -1
		var closeOthersIdx = -1
		var closeSavedReq bool

		for i, tab := range a.Docs.Tabs {
			idx := i
			active := idx == a.Docs.ActiveIndex
			item := ui.Row(c.Key(tab.ID)).Height(29).MaxWidth(240).
				Padding(0, 8, 0, 14).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if active {
				item.Background(toUIColor(pal.TabActiveBg))
				item.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, toUIColor(pal.Accent), 0)
				})
			} else if item.Hovered() {
				item.Background(toUIColor(pal.SidebarHover))
			}

			item.ContextMenu(func(m *ui.Menu) {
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

			itemHovered := item.Hovered()
			item.Children(func() {
				fg := toUIColor(pal.EditorMuted)
				if active {
					fg = toUIColor(pal.EditorFg)
				}
				txt := ui.Text(c, tab.Title()).FontSize(12).SingleLine().TextColor(fg)
				if active {
					txt.FontWeight(500)
				}

				if tab.Modified() && !itemHovered {
					ui.Box(c).Size(6, 6).Radius(3).Background(toUIColor(pal.Accent)).Margin(0, 4, 0, 2)
				} else {
					closeBtn := ui.ButtonBase(c).Size(18, 18).Radius(4).Center().
						Label(tr.Tabs.Close + " " + tab.Title()).Cursor(ui.CursorPointer)
					if !active && !itemHovered {
						closeBtn.Opacity(0)
					}
					if closeBtn.Hovered() {
						closeBtn.Background(toUIColor(pal.FloatHover))
					}
					closeFg := toUIColor(pal.EditorMuted)
					if closeBtn.Hovered() {
						closeFg = toUIColor(pal.Accent)
					}
					closeBtn.Children(func() {
						ui.Icon(c, iconClose).Size(11, 11).TextColor(closeFg)
					})
					if closeBtn.Clicked() {
						closeIdx = idx
					}
				}
			})
			if item.Clicked() && closeIdx != idx {
				activateIdx = idx
			}
		}

		newBtn := ui.ButtonBase(c).Size(29, 29).Center().
			Tooltip(tr.Menu.NewTab).Label(tr.Menu.NewTab).Cursor(ui.CursorPointer)
		if newBtn.Hovered() {
			newBtn.Background(toUIColor(pal.SidebarHover))
		}
		plusCol := toUIColor(pal.EditorMuted)
		if newBtn.Hovered() {
			plusCol = toUIColor(pal.Accent)
		}
		newBtn.Children(func() {
			ui.Icon(c, iconPlus).Size(13, 13).TextColor(plusCol)
		})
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

func (a *App) renderPinnedFloatingToolbar(c *ui.Context, pal theme.Palette, tab *document.Tab, paneW float32) {
	if !a.Prefs.ShowToolbar || tab == nil || a.Prefs.EditorMode == config.ModeRead {
		return
	}
	// When text is selected in Live mode, the contextual selection format pill
	// already floats directly over the selection, avoiding duplicate toolbars.
	if a.Prefs.EditorMode == config.ModeLive {
		anchor, caret := tab.Rich.Selection()
		if anchor != caret {
			return
		}
	}
	const pillW float32 = 258
	x := max(float32(12), (paneW-pillW)/2)
	a.renderFormatPillAt(c, pal, tab, x, 10)
}

type (
	editorViewKey    struct{ id int }
	headingGutterKey struct{ para int }
)

func (a *App) renderEditorSurface(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	tab := a.Docs.Active()
	if tab == nil {
		a.renderEmptyTabState(c, pal)
		return
	}

	switch a.Prefs.EditorMode {
	case config.ModeSplit:
		a.configureSourceEditorState(tab, pal)
		a.configureMarkdownPreview(tab, pal)
		ui.SplitPercent(c, &a.SplitPercent, func() {
			ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).
				BorderWidth(0, 1, 0, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
				editor.View(c.Key(tab.ID), tab.Source).Grow(1).AlignSelf(ui.Stretch)
				if tab.HasUnrecordedSourceChanges() {
					tab.RecordSourceChanges()
					a.RefreshWindowChrome()
				}
			})
		}, func() {
			ui.Scroll(c).TrackScroll(&a.previewScrl).Fill().Padding(28, 40, 80, 40).
				Background(toUIColor(pal.EditorBg)).Children(func() {
				ui.Column(c).MaxWidth(editorAreaTargetWidth).AlignSelf(ui.Center).Children(func() {
					markdown.View(c.Key(tab.ID), tab.Source.Buffer.String(), &tab.Preview)
				})
			})
		}).SplitReset(50).SplitGap(0).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)

	case config.ModeSource:
		a.configureSourceEditorState(tab, pal)
		winW, _ := c.Size()
		paneW := a.estimatedEditorPaneWidth(winW)
		host := ui.Box(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Clip().Background(toUIColor(pal.EditorBg))
		if b := host.Bounds(); b.W > 0 {
			paneW = b.W
		}
		host.Children(func() {
			editor.View(c.Key(editorViewKey{tab.ID}), tab.Source).Fill()
			if tab.HasUnrecordedSourceChanges() {
				tab.RecordSourceChanges()
				a.RefreshWindowChrome()
			}
			a.renderPinnedFloatingToolbar(c, pal, tab, paneW)
		})

	case config.ModeRead:
		a.configureMarkdownPreview(tab, pal)
		winW, _ := c.Size()
		paneW := a.estimatedEditorPaneWidth(winW)
		padX := a.editorialSidePadding(paneW)

		ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Background(toUIColor(pal.EditorBg)).Children(func() {
			ui.Row(c).AlignSelf(ui.Stretch).Padding(6, padX, 6, padX).Background(toUIColor(pal.AccentSoft)).Children(func() {
				ui.Text(c, tr.Editor.ReadOnlyBanner).FontSize(12).TextColor(toUIColor(pal.EditorFg))
			})
			ui.Scroll(c).TrackScroll(&a.previewScrl).Grow(1).MinHeight(0).
				Padding(28, padX, 96, padX).Children(func() {
				markdown.View(c.Key(tab.ID), tab.Markdown(), &tab.Preview)
			})
		})

	default:
		// ModeLive: Native GPU WYSIWYG Markdown editor matching MarkText's
		// centered editorial prose column, flush edge scrollbar, left heading
		// gutter markers, and floating selection format pill.
		winW, winH := c.Size()
		paneW := a.estimatedEditorPaneWidth(winW)
		padX := a.editorialSidePadding(paneW)

		topPad := float32(54)
		if a.Prefs.TypewriterMode {
			topPad = 120
		}

		host := ui.Box(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Clip().
			Background(toUIColor(pal.EditorBg))
		if b := host.Bounds(); b.W > 0 {
			paneW = b.W
			padX = a.editorialSidePadding(paneW)
		}
		paneH := winH
		if b := host.Bounds(); b.H > 0 {
			paneH = b.H
		}

		host.Children(func() {
			ed := richtext.Editor(c.Key(editorViewKey{tab.ID}), tab.Rich, richtext.EditorOptions{
				Label:       tab.Title(),
				Placeholder: tr.Editor.Placeholder,
				Font: ui.Font{
					Size:       float32(a.Prefs.FontSize),
					LineHeight: float32(a.Prefs.LineHeight),
				},
				OnLinkCommand: func() {
					a.openLinkDialog(tab)
				},
				Theme:        buildRichTextTheme(pal, a.Prefs, padX, topPad),
				Spans:        highlightCodeBlockSpans(pal),
				SpansVersion: a.themeSpansVersion,
			}).Fill().Background(ui.Transparent).Border(0, ui.Transparent).Radius(0)

			if ed.Changed() {
				tab.MarkRichEdited()
				a.RefreshWindowChrome()
			}

			a.renderHeadingGutter(c, pal, tab, padX, paneH)
			a.renderPinnedFloatingToolbar(c, pal, tab, paneW)
			a.renderFloatingFormatBar(c, pal, tab, paneW)
		})
	}
}

func (a *App) estimatedEditorPaneWidth(winW float32) float32 {
	if winW <= 0 {
		winW = 1024
	}
	if a.Prefs.ShowSidebar {
		return max(360, winW-a.SidebarWidth)
	}
	return winW
}

func (a *App) editorialSidePadding(paneW float32) float32 {
	target := float32(editorAreaTargetWidth)
	if a.Prefs.FocusMode {
		target = focusModeTargetWidth
	}
	return max(float32(minEditorSidePad), (paneW-target)/2)
}

func (a *App) renderHeadingGutter(c *ui.Context, pal theme.Palette, tab *document.Tab, padX, paneH float32) {
	if padX < 40 {
		return
	}
	visible := tab.Rich.VisibleParagraphs()
	if len(visible) == 0 {
		return
	}
	docText := tab.Rich.Text()
	paraCount := docText.ParagraphCount()
	headingLevels := make([]int, paraCount)
	idx := 0
	for _, p := range docText.Paragraphs() {
		if idx < paraCount {
			headingLevels[idx] = p.Style.Heading
		}
		idx++
	}

	scales := [6]float32{1.875, 1.5, 1.375, 1.25, 1.125, 1.0}
	baseFont := float32(a.Prefs.FontSize)
	gutterX := max(float32(8), padX-36)

	for _, pb := range visible {
		if pb.Index < 0 || pb.Index >= len(headingLevels) {
			continue
		}
		lvl := headingLevels[pb.Index]
		if lvl < 1 || lvl > 6 {
			continue
		}
		if pb.Top+pb.Height < 0 || pb.Top > paneH {
			continue
		}
		// Optically align the small H1..H6 tag with the heading's baseline.
		yOffset := baseFont * scales[lvl-1] * 0.24
		ui.Text(c.Key(headingGutterKey{pb.Index}), fmt.Sprintf("H%d", lvl)).
			Absolute().Left(gutterX).Top(pb.Top + yOffset).
			FontSize(11).FontWeight(500).
			TextColor(toUIColor(pal.EditorMuted.WithAlpha(160))).
			PassThrough()
	}
}

func (a *App) renderFloatingFormatBar(c *ui.Context, pal theme.Palette, tab *document.Tab, paneW float32) {
	anchor, caret := tab.Rich.Selection()
	if anchor == caret {
		return
	}
	caretRect, ok := tab.Rich.CaretRect()
	if !ok {
		return
	}

	const pillW float32 = 258
	const pillH float32 = 34

	x := caretRect.X - pillW/2
	maxX := max(float32(12), paneW-pillW-12)
	if x < 12 {
		x = 12
	} else if x > maxX {
		x = maxX
	}

	y := caretRect.Y - pillH - 12
	if y < 6 {
		y = caretRect.Y + caretRect.H + 10
	}

	a.renderFormatPillAt(c, pal, tab, x, y)
}

func (a *App) renderFormatPillAt(c *ui.Context, pal theme.Palette, tab *document.Tab, x, y float32) {
	tr := i18n.T()
	isLive := a.Prefs.EditorMode == config.ModeLive
	var fmtState richtext.Formatting
	if isLive {
		fmtState = tab.Rich.Formatting()
	}

	const pillH float32 = 34

	pillBtn := func(key string, icon *ui.SVG, tip string, active bool, fn func()) {
		btn := ui.ButtonBase(c.Key(key)).Size(28, 26).Radius(4).Center().
			KeepFocus().Tooltip(tip).Label(tip).Cursor(ui.CursorPointer)
		if active {
			btn.Background(toUIColor(pal.AccentSoft))
		} else if btn.Hovered() {
			btn.Background(toUIColor(pal.FloatHover))
		}
		fg := toUIColor(pal.EditorFg)
		if active {
			fg = toUIColor(pal.Accent)
		}
		btn.Children(func() {
			ui.Icon(c, icon).Size(14, 14).TextColor(fg)
		})
		if btn.Clicked() {
			fn()
		}
	}

	ui.Row(c).Absolute().Left(x).Top(y).Height(pillH).Padding(0, 6).Gap(2).
		Radius(7).AlignItems(ui.Center).KeepFocus().
		Background(toUIColor(pal.FloatBg)).
		Border(1, toUIColor(pal.FloatBorder)).
		Shadow(0, 6, 18, 0, toUIColor(pal.FloatShadow)).Children(func() {
		pillBtn("fp-bold", iconFmtBold, tr.Menu.Bold, isLive && fmtState.Bold == richtext.FormatOn, a.ActionFormatBold)
		pillBtn("fp-italic", iconFmtItalic, tr.Menu.Italic, isLive && fmtState.Italic == richtext.FormatOn, a.ActionFormatItalic)
		pillBtn("fp-strike", iconFmtStrike, tr.Menu.Strikethrough, isLive && fmtState.Strikethrough == richtext.FormatOn, a.ActionFormatStrike)
		pillBtn("fp-code", iconFmtCode, tr.Menu.InlineCode, isLive && fmtState.Code == richtext.FormatOn, a.ActionFormatInlineCode)
		pillBtn("fp-link", iconFmtLink, tr.Menu.Hyperlink, isLive && fmtState.Link != "", func() { a.openLinkDialog(tab) })
		pillBtn("fp-hl", iconFmtHighlight, tr.Menu.Highlight, isLive && fmtState.Underline == richtext.FormatOn, a.ActionFormatHighlight)
		pillBtn("fp-quote", iconFmtQuote, tr.Menu.QuoteBlock, isLive && fmtState.Paragraph.Quote, a.ActionFormatQuote)

		ui.Box(c).Width(1).Height(16).Margin(0, 3).Background(toUIColor(pal.FloatBorder))

		pillBtn("fp-clear", iconFmtClear, tr.Menu.ClearFormat, false, a.ActionClearFormat)
	})
}

func (a *App) renderEmptyTabState(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).
		Center().Padding(32).Gap(16).Background(toUIColor(pal.EditorBg)).Children(func() {
		ui.Icon(c, svgBrandMark).Size(52, 52).TextColor(toUIColor(pal.EditorMuted.WithAlpha(115)))
		ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(16).FontWeight(500).TextColor(toUIColor(pal.EditorFg))

		createBtn := ui.PrimaryButton(c, tr.Menu.NewTab).Padding(7, 20).Radius(5)
		if createBtn.Clicked() {
			a.ActionNewTab()
		}

		ui.Row(c).Gap(16).Padding(4, 0, 0, 0).Justify(ui.Center).Children(func() {
			subtleAction := func(label string, fn func()) {
				btn := ui.ButtonBase(c).Padding(4, 6).Radius(4).Cursor(ui.CursorPointer)
				col := toUIColor(pal.EditorMuted)
				if btn.Hovered() {
					col = toUIColor(pal.Accent)
				}
				btn.Children(func() {
					ui.Text(c, label).FontSize(12).TextColor(col)
				})
				if btn.Clicked() {
					fn()
				}
			}

			if a.Win != nil {
				subtleAction(tr.Menu.OpenFile, a.PromptOpenFile)
				subtleAction(tr.Menu.OpenFolder, a.PromptOpenFolder)
			}
			subtleAction(tr.Menu.MarkdownReference, a.ActionOpenMarkdownGuide)
		})

		if len(a.Prefs.RecentFiles) > 0 {
			ui.Column(c).Width(400).MaxWidth(440).Padding(14, 4, 0, 4).Gap(4).Children(func() {
				ui.Text(c, tr.Menu.OpenRecent).FontSize(11).FontWeight(600).
					TextColor(toUIColor(pal.EditorMuted)).Padding(0, 8, 4, 8)
				limit := min(5, len(a.Prefs.RecentFiles))
				var openRecent string
				for i := range limit {
					recentPath := a.Prefs.RecentFiles[i]
					row := ui.Row(c.Key(recentPath)).Padding(5, 8).Radius(5).Gap(8).
						AlignItems(ui.Center).AlignSelf(ui.Stretch).Cursor(ui.CursorPointer)
					if row.Hovered() {
						row.Background(toUIColor(pal.SidebarHover))
					}
					row.Children(func() {
						ui.Icon(c, iconFileDoc).Size(13, 13).TextColor(toUIColor(pal.Icon))
						ui.Text(c, filepath.Base(recentPath)).FontSize(12).FontWeight(500).SingleLine().
							TextColor(toUIColor(pal.EditorFg))
						ui.Text(c, filepath.Dir(recentPath)).FontSize(11).SingleLine().Grow(1).
							TextColor(toUIColor(pal.EditorMuted))
					})
					if row.Clicked() {
						openRecent = recentPath
					}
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

	ui.Row(c).Height(26).AlignSelf(ui.Stretch).Background(toUIColor(pal.StatusBarBg)).
		BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.SidebarBorder)).
		Padding(0, 12).Gap(14).AlignItems(ui.Center).Children(func() {
		if tab == nil {
			ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
		} else {
			stats := mdutil.ComputeStats(tab.Markdown())
			if a.Prefs.EditorMode == config.ModeSource || a.Prefs.EditorMode == config.ModeSplit {
				pos := tab.Source.CursorPos()
				ui.Text(c, fmt.Sprintf(tr.Status.LineCol, pos.Line+1, pos.Col+1)).
					FontSize(11).TextColor(toUIColor(pal.EditorMuted))
			}
			ui.Text(c, fmt.Sprintf(tr.Status.Words, stats.Words)).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, fmt.Sprintf(tr.Status.Characters, stats.Characters)).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, fmt.Sprintf(tr.Status.Paragraphs, stats.Paragraphs)).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
		}

		ui.Spacer(c)

		themeBtn := ui.ButtonBase(c).Padding(2, 6).Radius(4).Tooltip(tr.Menu.Theme).Cursor(ui.CursorPointer)
		if themeBtn.Hovered() {
			themeBtn.Background(toUIColor(pal.SidebarHover))
		}
		themeBtn.Children(func() {
			ui.Text(c, pal.DisplayName()).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
		})
		if themeBtn.Clicked() {
			a.ActionCycleTheme()
		}

		ui.Text(c, tr.Status.UTF8).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
		ui.Text(c, langLabel).FontSize(11).FontWeight(600).TextColor(toUIColor(pal.Accent))
	})
}

func (a *App) configureSourceEditorState(tab *document.Tab, pal theme.Palette) {
	tab.Source.Font = ui.Font{Size: float32(a.Prefs.CodeFontSize)}
	tab.Source.LineHeight = float32(a.Prefs.LineHeight)
	tab.Source.TabSize = a.Prefs.TabSize
	tab.Source.SoftWrap = a.Prefs.WordWrap
	if a.Prefs.ShowLineNumbers {
		tab.Source.LineNumbers = editor.LineNumbersOn
	} else {
		tab.Source.LineNumbers = editor.LineNumbersOff
	}
	tab.Source.Theme = buildSourceEditorTheme(pal)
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
