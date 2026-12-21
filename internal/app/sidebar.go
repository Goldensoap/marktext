package app

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
	mdutil "github.com/marktext/marktext/internal/markdown"
	"github.com/marktext/marktext/internal/theme"
	"github.com/marktext/marktext/internal/workspace"
)

const (
	sidebarRailWidth  = 44
	titleBarHeightDIP = 32
)

func (a *App) renderSidebar(c *ui.Context, pal theme.Palette) {
	bar := c.TitleBar()
	topInset := max(bar.Bottom, float32(titleBarHeightDIP))

	ui.Column(c).Fill().Background(toUIColor(pal.SidebarBg)).
		BorderWidth(0, 1, 0, 0).BorderColor(toUIColor(pal.SidebarBorder)).Children(func() {
		// Top window-chrome strip seamlessly matches the editor's 32px titlebar
		// while respecting macOS traffic lights (bar.Left > 0) or hosting the
		// Windows/Linux frameless menu trigger.
		ui.Row(c).Height(topInset).AlignSelf(ui.Stretch).AlignItems(ui.Center).
			Padding(0, 8, 0, max(bar.Left, 6)).DragWindow().Children(func() {
			if bar.Left == 0 {
				a.renderAppMenuButton(c, pal)
			}
		})

		ui.Row(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			a.renderSidebarRail(c, pal)
			ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
				switch a.Prefs.SidebarTab {
				case config.SidebarSearch:
					a.renderSearchPanel(c, pal)
				case config.SidebarOutline:
					a.renderOutlinePanel(c, pal)
				case config.SidebarGit:
					a.renderGitGraphSidebarPanel(c, pal)
				default:
					a.renderFilesPanel(c, pal)
				}
			})
		})
	})
}

func (a *App) renderSidebarRail(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()

	railBtn := func(key string, icon *ui.SVG, tip string, active bool, onClick func()) {
		btn := ui.ButtonBase(c.Key(key)).Size(32, 32).Radius(6).Center().
			Tooltip(tip).Label(tip).Cursor(ui.CursorPointer)
		if btn.Hovered() {
			btn.Background(toUIColor(pal.SidebarHover))
		}
		fg := toUIColor(pal.Icon)
		if active {
			fg = toUIColor(pal.IconActive)
		} else if btn.Hovered() {
			fg = toUIColor(pal.EditorFg)
		}
		if active {
			btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
				indicator := ui.Rect{X: r.X - 6, Y: r.Y + 6, W: 2, H: r.H - 12}
				p.Fill(indicator, toUIColor(pal.Accent), 1)
			})
		}
		btn.Children(func() {
			ui.Icon(c, icon).Size(18, 18).TextColor(fg)
		})
		if btn.Clicked() {
			onClick()
		}
	}

	ui.Column(c).Width(sidebarRailWidth).Shrink(0).AlignSelf(ui.Stretch).
		AlignItems(ui.Center).Padding(4, 0, 12, 0).Gap(10).Children(func() {
		railBtn("rail-files", iconRailFiles, tr.Sidebar.Files, a.Prefs.SidebarTab == config.SidebarFiles, func() {
			a.Prefs.SidebarTab = config.SidebarFiles
			a.SavePreferences()
		})
		railBtn("rail-search", iconRailSearch, tr.Sidebar.Search, a.Prefs.SidebarTab == config.SidebarSearch, func() {
			a.Prefs.SidebarTab = config.SidebarSearch
			a.SavePreferences()
		})
		railBtn("rail-outline", iconRailToc, tr.Sidebar.Outline, a.Prefs.SidebarTab == config.SidebarOutline, func() {
			a.Prefs.SidebarTab = config.SidebarOutline
			a.SavePreferences()
		})
		railBtn("rail-git", iconRailGit, tr.Sidebar.GitGraph, a.Prefs.SidebarTab == config.SidebarGit, func() {
			a.ActionShowGitGraphSidebar()
		})

		ui.Spacer(c)

		themeIcon := iconThemeDark
		if pal.IsDark {
			themeIcon = iconThemeLight
		}
		railBtn("rail-theme", themeIcon, tr.Menu.Theme+" · "+pal.DisplayName(), false, func() {
			a.ActionCycleTheme()
		})
		railBtn("rail-prefs", iconSettings, tr.Toolbar.Preferences, a.PrefsOpen, func() {
			a.PrefsOpen = true
		})
	})
}

func (a *App) renderFilesPanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	activeTab := a.Docs.Active()

	headerTitle := tr.Sidebar.Files
	if a.FolderRoot != nil && a.FolderRoot.Name != "" {
		headerTitle = a.FolderRoot.Name
	}

	miniIconBtn := func(key string, icon *ui.SVG, tip string, fn func()) {
		b := ui.ButtonBase(c.Key(key)).Size(24, 24).Radius(4).Center().
			Tooltip(tip).Label(tip).Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(toUIColor(pal.SidebarHover))
		}
		fg := toUIColor(pal.Icon)
		if b.Hovered() {
			fg = toUIColor(pal.EditorFg)
		}
		b.Children(func() {
			ui.Icon(c, icon).Size(14, 14).TextColor(fg)
		})
		if b.Clicked() {
			fn()
		}
	}

	ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 10, 8, 8).Gap(2).AlignItems(ui.Center).Children(func() {
		ui.Text(c, headerTitle).FontSize(13).FontWeight(600).SingleLine().Grow(1).
			TextColor(toUIColor(pal.EditorFg))
		if a.FolderPath != "" {
			miniIconBtn("hdr-new-file", iconFilePlus, tr.Sidebar.NewFile, func() {
				a.NewEntryDir = false
				a.NewEntryName = ""
				a.NewEntryOpen = true
			})
			miniIconBtn("hdr-new-dir", iconFolderPlus, tr.Sidebar.NewFolder, func() {
				a.NewEntryDir = true
				a.NewEntryName = ""
				a.NewEntryOpen = true
			})
			miniIconBtn("hdr-refresh", iconRefresh, tr.Sidebar.Refresh, func() {
				a.ReloadFolderTree()
			})
		}
		miniIconBtn("hdr-open-dir", iconFolderOpen, tr.Sidebar.OpenFolderAction, func() {
			a.PromptOpenFolder()
		})
	})

	ui.Scroll(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
		ui.Column(c).AlignSelf(ui.Stretch).Padding(0, 0, 16, 0).Children(func() {
			// Opened Files collapsible section.
			secHeader := ui.Row(c).AlignSelf(ui.Stretch).Height(26).Padding(0, 10, 0, 8).Gap(6).
				AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if secHeader.Hovered() {
				secHeader.Background(toUIColor(pal.SidebarHover))
			}
			secHeader.Children(func() {
				chev := iconChevronDown
				if a.OpenedFilesCollapsed {
					chev = iconChevronRight
				}
				ui.Icon(c, chev).Size(12, 12).TextColor(toUIColor(pal.EditorMuted))
				ui.Text(c, tr.Sidebar.OpenedFiles).FontSize(11).FontWeight(600).
					TextColor(toUIColor(pal.EditorMuted)).Grow(1)
			})
			if secHeader.Clicked() {
				a.OpenedFilesCollapsed = !a.OpenedFilesCollapsed
			}

			if !a.OpenedFilesCollapsed {
				if len(a.Docs.Tabs) == 0 {
					ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(12).
						TextColor(toUIColor(pal.EditorMuted)).Padding(6, 12, 8, 24)
				} else {
					var closeReq = -1
					var selectReq = -1
					for i, tab := range a.Docs.Tabs {
						idx := i
						isCurrent := idx == a.Docs.ActiveIndex
						row := ui.Row(c.Key(tab.ID)).AlignSelf(ui.Stretch).Height(28).
							Padding(0, 8, 0, 22).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
						if isCurrent {
							row.Background(toUIColor(pal.SidebarActive))
							row.DrawOver(func(p *ui.Painter, r ui.Rect) {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, toUIColor(pal.Accent), 0)
							})
						} else if row.Hovered() {
							row.Background(toUIColor(pal.SidebarHover))
						}
						rowHovered := row.Hovered()
						row.Children(func() {
							textCol := toUIColor(pal.SidebarFg)
							if isCurrent {
								textCol = toUIColor(pal.Accent)
							}
							ui.Text(c, tab.Title()).FontSize(13).SingleLine().Grow(1).TextColor(textCol)

							showClose := rowHovered || isCurrent
							if tab.Modified() && !rowHovered {
								ui.Box(c).Size(6, 6).Radius(3).Background(toUIColor(pal.Accent)).Margin(0, 5, 0, 0)
							} else if showClose {
								closeBtn := ui.ButtonBase(c).Size(18, 18).Radius(4).Center().
									Label(tr.Tabs.Close + " " + tab.Title()).Cursor(ui.CursorPointer)
								if closeBtn.Hovered() {
									closeBtn.Background(toUIColor(pal.FloatHover))
								}
								closeBtn.Children(func() {
									ui.Icon(c, iconClose).Size(11, 11).TextColor(toUIColor(pal.EditorMuted))
								})
								if closeBtn.Clicked() {
									closeReq = idx
								}
							}
						})
						if row.Clicked() && closeReq != idx {
							selectReq = idx
						}
					}
					if closeReq >= 0 {
						a.RequestCloseTab(closeReq)
					} else if selectReq >= 0 {
						a.SelectTab(selectReq)
					}
				}
			}

			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Margin(8, 12).Background(toUIColor(pal.SidebarBorder))

			// Project Folder section.
			if a.FolderRoot == nil {
				a.renderEmptyFolderState(c, pal)
				return
			}

			var openPath string
			var deletePath string
			var revealPath string
			var renderNode func(n *workspace.Node, depth int)
			renderNode = func(n *workspace.Node, depth int) {
				indent := float32(10 + depth*12)
				if n.IsDir {
					row := ui.Row(c.Key(n.Path)).AlignSelf(ui.Stretch).Height(28).
						Padding(0, 10, 0, indent).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					if row.Hovered() {
						row.Background(toUIColor(pal.SidebarHover))
					}
					row.ContextMenu(func(m *ui.Menu) {
						if m.Item(tr.Sidebar.Refresh).Chosen() {
							a.ReloadFolderTree()
						}
						if a.Win != nil && m.Item("Explorer / Finder").Chosen() {
							revealPath = n.Path
						}
					})
					row.Children(func() {
						chev := iconChevronRight
						if n.Open {
							chev = iconChevronDown
						}
						ui.Icon(c, chev).Size(11, 11).TextColor(toUIColor(pal.EditorMuted))
						ui.Icon(c, iconFolder).Size(14, 14).TextColor(toUIColor(pal.Icon))
						ui.Text(c, n.Name).FontSize(13).SingleLine().Grow(1).TextColor(toUIColor(pal.SidebarFg))
					})
					if row.Clicked() {
						n.Open = !n.Open
					}
					if n.Open {
						for _, child := range n.Children {
							renderNode(child, depth+1)
						}
					}
					return
				}

				selected := activeTab != nil && activeTab.FilePath != "" && sameCleanPath(activeTab.FilePath, n.Path)
				row := ui.Row(c.Key(n.Path)).AlignSelf(ui.Stretch).Height(28).
					Padding(0, 10, 0, indent+14).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if selected {
					row.Background(toUIColor(pal.SidebarActive))
					row.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, toUIColor(pal.Accent), 0)
					})
				} else if row.Hovered() {
					row.Background(toUIColor(pal.SidebarHover))
				}
				row.ContextMenu(func(m *ui.Menu) {
					if m.Item(tr.Sidebar.Delete).Chosen() {
						deletePath = n.Path
					}
				})
				row.Children(func() {
					iconCol := toUIColor(pal.Icon)
					textCol := toUIColor(pal.SidebarFg)
					if selected {
						iconCol = toUIColor(pal.Accent)
						textCol = toUIColor(pal.Accent)
					}
					ui.Icon(c, iconFileDoc).Size(13, 13).TextColor(iconCol)
					ui.Text(c, n.Name).FontSize(13).SingleLine().Grow(1).TextColor(textCol)
				})
				if row.Clicked() {
					openPath = n.Path
				}
			}
			renderNode(a.FolderRoot, 0)

			if openPath != "" {
				_, _ = a.OpenFilePath(openPath)
			}
			if revealPath != "" {
				mygo.Shell.ShowItemInFolder(revealPath)
			}
			if deletePath != "" {
				err := os.Remove(deletePath)
				if err == nil {
					a.ReloadFolderTree()
				}
			}
		})
	})
}

func (a *App) renderEmptyFolderState(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	art := svgEmptySidebarLight
	if pal.IsDark {
		art = svgEmptySidebarDark
	}
	ui.Column(c).AlignSelf(ui.Stretch).Center().Padding(28, 12, 20, 12).Gap(12).Children(func() {
		ui.Image(c, art).Size(124, 92)
		ui.Text(c, tr.Sidebar.NoFolderOpen).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
		openBtn := ui.PrimaryButton(c, tr.Sidebar.OpenFolderAction).Padding(5, 14).Radius(5)
		if openBtn.Clicked() {
			a.PromptOpenFolder()
		}
	})
}

func (a *App) renderOutlinePanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	activeTab := a.Docs.Active()

	ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 10, 8, 8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, tr.Sidebar.Outline).FontSize(13).FontWeight(600).TextColor(toUIColor(pal.EditorFg))
	})

	if activeTab == nil {
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(20, 12).Children(func() {
			ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
		})
		return
	}
	headings := mdutil.ExtractOutline(activeTab.Markdown())

	if len(headings) == 0 {
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(20, 12).Children(func() {
			ui.Text(c, tr.Sidebar.EmptyOutline).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
		})
		return
	}

	ui.Scroll(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
		ui.Column(c).AlignSelf(ui.Stretch).Padding(2, 0, 16, 0).Children(func() {
			for i, h := range headings {
				heading := h
				indent := float32(10 + (heading.Level-1)*12)
				row := ui.Row(c.Key(i)).AlignSelf(ui.Stretch).Height(28).
					Padding(0, 10, 0, indent).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if row.Hovered() {
					row.Background(toUIColor(pal.SidebarHover))
				}
				row.Children(func() {
					txtCol := toUIColor(pal.SidebarFg)
					if heading.Level == 1 {
						txtCol = toUIColor(pal.EditorFg)
					}
					if row.Hovered() {
						txtCol = toUIColor(pal.Accent)
					}
					lbl := ui.Text(c, heading.Text).FontSize(13).SingleLine().Grow(1).TextColor(txtCol)
					if heading.Level <= 2 {
						lbl.FontWeight(500)
					}
				})
				if row.Clicked() {
					a.ActionJumpToHeading(heading, i)
				}
			}
		})
	})
}

func (a *App) renderSearchPanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()

	// Clean underline-style search bar echoing MarkText's signature sidebar search.
	var queryChanged bool
	var querySubmitted bool
	searchWrap := ui.Row(c).AlignSelf(ui.Stretch).Margin(4, 12, 10, 6).Padding(4, 2, 6, 2).
		Gap(6).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.SidebarBorder))

	searchWrap.Children(func() {
		input := ui.TextInputBase(c, &a.SearchQuery).Grow(1).MinWidth(0).
			FontSize(13).TextColor(toUIColor(pal.EditorFg)).
			Placeholder(tr.Sidebar.SearchPlaceholder).
			PlaceholderColor(toUIColor(pal.EditorMuted)).
			Label(tr.Sidebar.Search)
		queryChanged = input.Changed()
		querySubmitted = input.Submitted()
		if input.Focused() {
			searchWrap.BorderColor(toUIColor(pal.Accent))
		}

		caseBtn := ui.ButtonBase(c).Size(22, 22).Radius(4).Center().
			Tooltip(tr.Editor.CaseSensitive).Label(tr.Editor.CaseSensitive).Cursor(ui.CursorPointer)
		if a.SearchCase {
			caseBtn.Background(toUIColor(pal.AccentSoft))
		} else if caseBtn.Hovered() {
			caseBtn.Background(toUIColor(pal.SidebarHover))
		}
		caseFg := toUIColor(pal.Icon)
		if a.SearchCase {
			caseFg = toUIColor(pal.Accent)
		}
		caseBtn.Children(func() {
			ui.Text(c, "Aa").FontSize(11).FontWeight(600).TextColor(caseFg)
		})
		if caseBtn.Clicked() {
			a.SearchCase = !a.SearchCase
			queryChanged = true
		}

		ui.Icon(c, iconRailSearch).Size(15, 15).TextColor(toUIColor(pal.Icon))
	})

	if a.FolderPath == "" {
		art := svgEmptySidebarLight
		if pal.IsDark {
			art = svgEmptySidebarDark
		}
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(0, 14, 48, 14).Gap(12).Children(func() {
			ui.Image(c, art).Size(132, 98)
			ui.Text(c, tr.Sidebar.SearchNoFolder).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
			openBtn := ui.PrimaryButton(c, tr.Sidebar.OpenFolderAction).Padding(5, 14).Radius(5)
			if openBtn.Clicked() {
				a.PromptOpenFolder()
			}
		})
		return
	}

	if queryChanged || querySubmitted || a.SearchQuery != a.lastSearchedQ || a.SearchCase != a.lastSearchedC {
		a.lastSearchedQ = a.SearchQuery
		a.lastSearchedC = a.SearchCase
		res, err := workspace.SearchFolder(a.FolderPath, a.SearchQuery, a.SearchCase)
		if err == nil {
			a.SearchResults = res
		}
	}

	if a.SearchQuery == "" {
		art := svgEmptySidebarLight
		if pal.IsDark {
			art = svgEmptySidebarDark
		}
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(0, 14, 48, 14).Gap(10).Children(func() {
			ui.Image(c, art).Size(132, 98)
			ui.Text(c, tr.Sidebar.SearchHint).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
		})
		return
	}

	if len(a.SearchResults.Hits) == 0 {
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(0, 14, 48, 14).Gap(8).Children(func() {
			ui.Text(c, tr.Sidebar.SearchNoResults).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
		})
		return
	}

	summary := fmt.Sprintf(tr.Sidebar.SearchMatchesCount, a.SearchResults.MatchedFiles, a.SearchResults.TotalMatches)
	ui.Text(c, summary).FontSize(11).TextColor(toUIColor(pal.EditorMuted)).Padding(0, 12, 6, 8)

	ui.Scroll(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
		ui.Column(c).AlignSelf(ui.Stretch).Padding(0, 0, 16, 0).Children(func() {
			for i, hit := range a.SearchResults.Hits {
				match := hit
				row := ui.Column(c.Key(i)).AlignSelf(ui.Stretch).Padding(6, 12, 6, 10).Gap(2).
					Cursor(ui.CursorPointer)
				if row.Hovered() {
					row.Background(toUIColor(pal.SidebarHover))
				}
				row.Children(func() {
					header := fmt.Sprintf("%s:%d", match.RelPath, match.Line)
					ui.Text(c, header).FontSize(12).FontWeight(600).SingleLine().TextColor(toUIColor(pal.Accent))
					ui.Text(c, match.Preview).FontSize(12).SingleLine().TextColor(toUIColor(pal.SidebarFg))
				})
				if row.Clicked() {
					a.ActionOpenSearchHit(match)
				}
			}
		})
	})
}

func sameCleanPath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if os.PathSeparator == '\\' {
		return ca == cb || equalFoldPath(ca, cb)
	}
	return ca == cb
}

func equalFoldPath(a, b string) bool {
	fi1, err1 := os.Stat(a)
	fi2, err2 := os.Stat(b)
	if err1 == nil && err2 == nil {
		return os.SameFile(fi1, fi2)
	}
	return false
}
