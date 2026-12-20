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

func (a *App) renderSidebar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	segIdx := sidebarTabIndex(a.Prefs.SidebarTab)

	ui.Column(c).Fill().Background(toUIColor(pal.SidebarBg)).Padding(10).Gap(8).Children(func() {
		seg := ui.Segmented(c, &segIdx, tr.Sidebar.Files, tr.Sidebar.Outline, tr.Sidebar.Search).
			FillEqually().Label(tr.Menu.ToggleSidebar)
		segChanged := seg.Changed()
		if segChanged {
			a.Prefs.SidebarTab = indexToSidebarTab(segIdx)
			a.SavePreferences()
		}

		switch a.Prefs.SidebarTab {
		case config.SidebarOutline:
			a.renderOutlinePanel(c, pal)
		case config.SidebarSearch:
			a.renderSearchPanel(c, pal)
		default:
			a.renderFilesPanel(c, pal)
		}
	})
}

func (a *App) renderFilesPanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	activeTab := a.Docs.Active()

	ui.Row(c).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
		openBtn := ui.Button(c, tr.Sidebar.OpenFolderAction).Padding(3, 8)
		if openBtn.Clicked() {
			a.PromptOpenFolder()
		}
		if a.FolderPath != "" {
			newFileBtn := ui.Button(c, "+ "+tr.Sidebar.NewFile).Padding(3, 8)
			if newFileBtn.Clicked() {
				a.NewEntryDir = false
				a.NewEntryName = ""
				a.NewEntryOpen = true
			}
			newDirBtn := ui.Button(c, "+ "+tr.Sidebar.NewFolder).Padding(3, 8)
			if newDirBtn.Clicked() {
				a.NewEntryDir = true
				a.NewEntryName = ""
				a.NewEntryOpen = true
			}
			refreshBtn := ui.Button(c, tr.Sidebar.Refresh).Padding(3, 8)
			if refreshBtn.Clicked() {
				a.ReloadFolderTree()
			}
		}
	})

	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Gap(10).AlignSelf(ui.Stretch).Children(func() {
			// Opened tabs list.
			ui.Text(c, tr.Sidebar.OpenedFiles).FontSize(12).Bold().TextColor(toUIColor(pal.EditorMuted))
			if len(a.Docs.Tabs) == 0 {
				ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).Padding(4, 4)
			} else {
				ui.Column(c).Gap(2).AlignSelf(ui.Stretch).Children(func() {
					var closeReq = -1
					for i, tab := range a.Docs.Tabs {
						idx := i
						label := tab.Title()
						if tab.Modified() {
							label = "● " + label
						}
						row := ui.Row(c.Key(tab.ID)).Padding(4, 8).Radius(5).Gap(6).AlignItems(ui.Center).AlignSelf(ui.Stretch)
						if idx == a.Docs.ActiveIndex {
							row.Background(toUIColor(pal.SidebarActive))
						}
						if row.Clicked() {
							a.SelectTab(idx)
						}
						row.Children(func() {
							ui.Text(c, label).Grow(1).FontSize(13)
							closeBtn := ui.Button(c, "×").Padding(1, 5).Label(tr.Tabs.Close + " " + tab.Title())
							if closeBtn.Clicked() {
								closeReq = idx
							}
						})
					}
					if closeReq >= 0 {
						a.RequestCloseTab(closeReq)
					}
				})
			}

			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Background(toUIColor(pal.Border))

			// Workspace folder tree.
			ui.Text(c, tr.Sidebar.ProjectFolder).FontSize(12).Bold().TextColor(toUIColor(pal.EditorMuted))
			if a.FolderRoot == nil {
				ui.Column(c).Padding(12, 4).Gap(8).Children(func() {
					ui.Text(c, tr.Sidebar.NoFolderOpen).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
				})
				return
			}

			var openPath string
			var deletePath string
			var revealPath string
			ui.Tree(c, func() {
				var buildNode func(n *workspace.Node)
				buildNode = func(n *workspace.Node) {
					if n.IsDir {
						item := ui.TreeItem(c.Key(n.Path), n.Name, &n.Open, func() {
							for _, child := range n.Children {
								buildNode(child)
							}
						})
						item.ContextMenu(func(m *ui.Menu) {
							if m.Item(tr.Sidebar.Refresh).Chosen() {
								a.ReloadFolderTree()
							}
							if a.Win != nil && m.Item(filepath.Base(n.Path)).Disabled(true).Chosen() {
								// Header label only.
							}
							if a.Win != nil && m.Item("Explorer / Finder").Chosen() {
								revealPath = n.Path
							}
						})
						return
					}

					selected := activeTab != nil && activeTab.FilePath != "" && sameCleanPath(activeTab.FilePath, n.Path)
					leaf := ui.TreeItem(c.Key(n.Path), n.Name, nil, nil).Selected(selected)
					if leaf.Clicked() {
						openPath = n.Path
					}
					leaf.ContextMenu(func(m *ui.Menu) {
						if m.Item(tr.Sidebar.Delete).Chosen() {
							deletePath = n.Path
						}
					})
				}
				buildNode(a.FolderRoot)
			})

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

func (a *App) renderOutlinePanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	activeTab := a.Docs.Active()
	if activeTab == nil {
		ui.Column(c).Padding(16, 8).Children(func() {
			ui.Text(c, tr.Tabs.NoTabsOpen).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
		})
		return
	}
	headings := mdutil.ExtractOutline(activeTab.Markdown())

	if len(headings) == 0 {
		ui.Column(c).Padding(16, 8).Children(func() {
			ui.Text(c, tr.Sidebar.EmptyOutline).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
		})
		return
	}

	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Gap(2).AlignSelf(ui.Stretch).Children(func() {
			for i, h := range headings {
				heading := h
				indent := float32((heading.Level - 1) * 12)
				prefix := fmt.Sprintf("H%d ", heading.Level)
				row := ui.Row(c.Key(i)).Padding(5, 8).PaddingStart(8 + indent).Radius(5).Gap(6).
					AlignItems(ui.Center).AlignSelf(ui.Stretch)
				if row.Clicked() {
					a.ActionJumpToHeading(heading, i)
				}
				row.Children(func() {
					ui.Text(c, prefix).FontSize(11).Bold().TextColor(toUIColor(pal.Accent))
					ui.Text(c, heading.Text).FontSize(13).Grow(1)
				})
			}
		})
	})
}

func (a *App) renderSearchPanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	if a.FolderPath == "" {
		ui.Column(c).Padding(16, 8).Gap(10).Children(func() {
			ui.Text(c, tr.Sidebar.SearchNoFolder).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
			openBtn := ui.Button(c, tr.Sidebar.OpenFolderAction)
			if openBtn.Clicked() {
				a.PromptOpenFolder()
			}
		})
		return
	}

	searchInput := ui.SearchField(c, &a.SearchQuery).
		Placeholder(tr.Sidebar.SearchPlaceholder).
		Label(tr.Sidebar.Search)
	queryChanged := searchInput.Changed()
	querySubmitted := searchInput.Submitted()

	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, tr.Editor.CaseSensitive).FontSize(12).Grow(1)
		caseSw := ui.Switch(c, &a.SearchCase).Label(tr.Editor.CaseSensitive)
		if caseSw.Changed() {
			queryChanged = true
		}
	})

	if queryChanged || querySubmitted || a.SearchQuery != a.lastSearchedQ || a.SearchCase != a.lastSearchedC {
		a.lastSearchedQ = a.SearchQuery
		a.lastSearchedC = a.SearchCase
		res, err := workspace.SearchFolder(a.FolderPath, a.SearchQuery, a.SearchCase)
		if err == nil {
			a.SearchResults = res
		}
	}

	if a.SearchQuery == "" {
		return
	}

	if len(a.SearchResults.Hits) == 0 {
		ui.Text(c, tr.Sidebar.SearchNoResults).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
		return
	}

	summary := fmt.Sprintf(tr.Sidebar.SearchMatchesCount, a.SearchResults.MatchedFiles, a.SearchResults.TotalMatches)
	ui.Text(c, summary).FontSize(12).TextColor(toUIColor(pal.EditorMuted))

	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Gap(4).AlignSelf(ui.Stretch).Children(func() {
			for i, hit := range a.SearchResults.Hits {
				match := hit
				card := ui.Column(c.Key(i)).Padding(6, 8).Radius(5).Gap(2).
					Background(toUIColor(pal.EditorBg)).Border(1, toUIColor(pal.Border)).
					AlignSelf(ui.Stretch)
				if card.Clicked() {
					a.ActionOpenSearchHit(match)
				}
				card.Children(func() {
					header := fmt.Sprintf("%s:%d", match.RelPath, match.Line)
					ui.Text(c, header).FontSize(12).Bold().TextColor(toUIColor(pal.Accent))
					ui.Text(c, match.Preview).FontSize(12).TextColor(toUIColor(pal.EditorFg))
				})
			}
		})
	})
}

func sidebarTabIndex(tab string) int {
	switch tab {
	case config.SidebarOutline:
		return 1
	case config.SidebarSearch:
		return 2
	default:
		return 0
	}
}

func indexToSidebarTab(idx int) string {
	switch idx {
	case 1:
		return config.SidebarOutline
	case 2:
		return config.SidebarSearch
	default:
		return config.SidebarFiles
	}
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
