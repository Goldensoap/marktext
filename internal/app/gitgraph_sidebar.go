package app

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/gitgraph"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
)

// renderGitGraphSidebarPanel renders a VS Code-style read-only Source Control
// sidebar showing Staged Changes and Working-Tree Changes, paired with the
// full-width Git Graph view in the main workspace.
func (a *App) renderGitGraphSidebarPanel(c *ui.Context, pal theme.Palette) {
	tr := i18n.T()
	a.EnsureGitGraphLoaded()

	miniIconBtn := func(key string, icon *ui.SVG, tip string, active bool, fn func()) {
		b := ui.ButtonBase(c.Key(key)).Size(24, 24).Radius(4).Center().
			Tooltip(tip).Label(tip).Cursor(ui.CursorPointer)
		if active {
			b.Background(toUIColor(pal.AccentSoft))
		} else if b.Hovered() {
			b.Background(toUIColor(pal.SidebarHover))
		}
		fg := toUIColor(pal.Icon)
		if active {
			fg = toUIColor(pal.Accent)
		} else if b.Hovered() {
			fg = toUIColor(pal.EditorFg)
		}
		b.Children(func() {
			ui.Icon(c, icon).Size(14, 14).TextColor(fg)
		})
		if b.Clicked() {
			fn()
		}
	}

	// Sidebar header matching VS Code Source Control: title + read-only tag +
	// Git Graph toggle and Refresh actions.
	ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 10, 8, 8).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, tr.GitGraph.SourceControlTitle).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).
			TextColor(toUIColor(pal.EditorFg))
		if a.Git.Status == gitStatusReady {
			ui.Box(c).Padding(1, 5).Radius(4).Background(toUIColor(pal.SidebarHover)).
				Border(1, toUIColor(pal.Border)).Children(func() {
				ui.Text(c, tr.GitGraph.ReadOnlyBadge).FontSize(10).TextColor(toUIColor(pal.EditorMuted))
			})
			miniIconBtn("git-sc-graph", iconRailGit, tr.GitGraph.OpenGitGraph, a.Git.Expanded, func() {
				if a.Git.Expanded {
					a.ActionCloseExpandedGitGraph()
				} else {
					a.ActionExpandGitGraph()
				}
			})
			miniIconBtn("git-sc-refresh", iconRefresh, tr.GitGraph.Refresh, false, func() {
				a.RefreshGitGraph()
			})
		}
	})

	switch a.Git.Status {
	case gitStatusNoFolder:
		a.renderGitEmptyState(c, pal, tr.GitGraph.NoFolderTitle, tr.GitGraph.NoFolderHint, true)
		return
	case gitStatusNotRepo:
		a.renderGitEmptyState(c, pal, tr.GitGraph.NotRepoTitle, tr.GitGraph.NotRepoHint, false)
		return
	case gitStatusNoGit:
		a.renderGitEmptyState(c, pal, tr.GitGraph.GitMissingTitle, tr.GitGraph.GitMissingHint, false)
		return
	case gitStatusError:
		a.renderGitEmptyState(c, pal, tr.GitGraph.SourceControlTitle, a.Git.ErrorMsg, false)
		return
	case gitStatusLoading, gitStatusIdle:
		if a.Git.Snapshot == nil {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(20, 14).Gap(8).Children(func() {
				ui.Text(c, tr.GitGraph.Loading).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}
	}

	snap := a.Git.Snapshot
	if snap == nil {
		return
	}

	staged, unstaged := splitWorkingTreeChanges(snap.UncommittedFiles)

	// Repository summary strip with repo name, active branch, and Git Graph shortcut.
	ui.Column(c).AlignSelf(ui.Stretch).Padding(0, 10, 8, 8).Gap(6).
		BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.SidebarBorder)).Children(func() {
		ui.Row(c).AlignSelf(ui.Stretch).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconFolder).Size(13, 13).TextColor(toUIColor(pal.Icon))
			ui.Text(c, snap.RepoName).FontSize(12.5).FontWeight(600).SingleLine().Ellipsis("…").
				Grow(1).MinWidth(0).TextColor(toUIColor(pal.EditorFg))
		})

		branchName := snap.HeadBranch
		if branchName == "" && snap.DetachedHead {
			branchName = tr.GitGraph.DetachedHead
		}
		ui.Row(c).AlignSelf(ui.Stretch).Gap(6).AlignItems(ui.Center).Children(func() {
			if branchName != "" {
				ui.Row(c).Height(20).Padding(0, 6).Radius(4).Gap(4).AlignItems(ui.Center).
					Grow(1).MinWidth(0).
					Background(toUIColor(pal.AccentSoft)).
					Border(1, toUIColor(pal.Accent.WithAlpha(120))).Children(func() {
					ui.Icon(c, iconGitBranch).Size(10, 10).TextColor(toUIColor(pal.Accent))
					ui.Text(c, branchName).FontSize(11).FontWeight(600).SingleLine().Ellipsis("…").
						Grow(1).MinWidth(0).TextColor(toUIColor(pal.Accent))
				})
			} else {
				ui.Spacer(c)
			}

			graphBtn := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(4).Gap(4).
				AlignItems(ui.Center).Shrink(0).Cursor(ui.CursorPointer).
				Label(tr.GitGraph.Title)
			if a.Git.Expanded {
				graphBtn.Background(toUIColor(pal.AccentSoft)).Border(1, toUIColor(pal.Accent.WithAlpha(130)))
			} else {
				graphBtn.Border(1, toUIColor(pal.Border))
				if graphBtn.Hovered() {
					graphBtn.Background(toUIColor(pal.SidebarHover))
				}
			}
			graphFg := toUIColor(pal.SidebarFg)
			if a.Git.Expanded {
				graphFg = toUIColor(pal.Accent)
			}
			graphBtn.Children(func() {
				ui.Icon(c, iconRailGit).Size(11, 11).TextColor(graphFg)
				ui.Text(c, tr.GitGraph.Title).FontSize(10.5).FontWeight(500).SingleLine().TextColor(graphFg)
			})
			if graphBtn.Clicked() {
				a.ActionExpandGitGraph()
			}
		})
	})

	// Scrollable Staged Changes & Working-Tree Changes lists.
	ui.Scroll(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
		ui.Column(c).AlignSelf(ui.Stretch).Padding(4, 0, 16, 0).Children(func() {
			if len(staged) == 0 && len(unstaged) == 0 {
				ui.Column(c).AlignSelf(ui.Stretch).Center().Padding(28, 14, 16, 14).Gap(10).Children(func() {
					ui.Text(c, tr.GitGraph.CleanWorkingTree).FontSize(12).
						TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
					if !a.Git.Expanded {
						btn := ui.Button(c, tr.GitGraph.OpenGitGraph)
						if btn.Clicked() {
							a.ActionExpandGitGraph()
						}
					}
				})
				return
			}

			if len(staged) > 0 {
				a.renderSourceControlSection(c, pal, "staged", tr.GitGraph.StagedChanges, staged, &a.Git.StagedCollapsed, true)
			}
			if len(unstaged) > 0 {
				a.renderSourceControlSection(c, pal, "unstaged", tr.GitGraph.WorkingChanges, unstaged, &a.Git.UnstagedCollapsed, false)
			}
		})
	})
}

func (a *App) renderSourceControlSection(
	c *ui.Context,
	pal theme.Palette,
	keyPrefix string,
	title string,
	files []gitgraph.FileChange,
	collapsed *bool,
	staged bool,
) {
	tr := i18n.T().GitGraph

	secHeader := ui.Row(c.Key(keyPrefix+"-hdr")).AlignSelf(ui.Stretch).Height(26).
		Padding(0, 10, 0, 8).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if secHeader.Hovered() {
		secHeader.Background(toUIColor(pal.SidebarHover))
	}
	secHeader.Children(func() {
		chev := iconChevronDown
		if *collapsed {
			chev = iconChevronRight
		}
		ui.Icon(c, chev).Size(12, 12).TextColor(toUIColor(pal.EditorMuted))
		ui.Text(c, title).FontSize(11.5).FontWeight(600).SingleLine().Grow(1).
			TextColor(toUIColor(pal.SidebarFg))

		ui.Box(c).MinWidth(18).Height(16).Padding(0, 5).Radius(8).Center().
			Background(toUIColor(pal.AccentSoft)).Children(func() {
			ui.Text(c, fmt.Sprintf("%d", len(files))).FontSize(10).FontWeight(700).
				FontFeatures("tnum").TextColor(toUIColor(pal.Accent))
		})
	})
	if secHeader.Clicked() {
		*collapsed = !*collapsed
	}
	if *collapsed {
		return
	}

	targetScope := gitDiffScopeUnstaged
	if staged {
		targetScope = gitDiffScopeStaged
	}

	var inspectFile *gitgraph.FileChange
	var openPath string

	for i, f := range files {
		file := f
		statusCode := file.UnstagedStatus
		if staged {
			statusCode = file.StagedStatus
		}
		if statusCode == "" {
			statusCode = file.Status
		}
		displayLetter := statusCode
		if displayLetter == "?" {
			displayLetter = "U"
		}

		selected := a.Git.Expanded &&
			a.Git.SelectedHash == gitgraph.UncommittedHash &&
			a.Git.SelectedFile == file.Path &&
			(a.Git.SelectedDiffScope == targetScope || a.Git.SelectedDiffScope == gitDiffScopeCombined)

		row := ui.Row(c.Key(fmt.Sprintf("%s-%d-%s", keyPrefix, i, file.Path))).
			AlignSelf(ui.Stretch).Height(26).Padding(0, 10, 0, 20).Gap(6).
			AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if selected {
			row.Background(toUIColor(pal.SidebarActive))
			row.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, toUIColor(pal.Accent), 0)
			})
		} else if row.Hovered() {
			row.Background(toUIColor(pal.SidebarHover))
		}
		rowHovered := row.Hovered()

		row.ContextMenu(func(m *ui.Menu) {
			if m.Item(tr.ViewDiff).Chosen() {
				chosen := file
				inspectFile = &chosen
			}
			if statusCode != "D" && m.Item(tr.OpenFileInEditor).Chosen() {
				openPath = file.Path
			}
		})

		row.Children(func() {
			statusCol := fileStatusColor(pal, statusCode)
			ui.Icon(c, iconFileDoc).Size(13, 13).TextColor(toUIColor(pal.Icon))

			nameCol := toUIColor(pal.SidebarFg)
			if statusCode == "D" {
				nameCol = toUIColor(pal.EditorMuted)
			} else if selected {
				nameCol = toUIColor(pal.Accent)
			}

			ui.Row(c).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Center).Clip().Children(func() {
				ui.Text(c, filepath.Base(file.Path)).FontSize(12.5).SingleLine().Ellipsis("…").
					TextColor(nameCol)
				dir := filepath.Dir(filepath.FromSlash(file.Path))
				if dir != "." && dir != "" {
					ui.Text(c, filepath.ToSlash(dir)).FontSize(11).SingleLine().TruncateMiddle().
						Grow(1).MinWidth(0).TextColor(toUIColor(pal.EditorMuted))
				}
			})

			if rowHovered && statusCode != "D" {
				openBtn := ui.ButtonBase(c).Size(18, 18).Radius(3).Center().
					Tooltip(tr.OpenFileInEditor).Label(tr.OpenFileInEditor).Cursor(ui.CursorPointer)
				if openBtn.Hovered() {
					openBtn.Background(toUIColor(pal.FloatHover))
				}
				openBtn.Children(func() {
					ui.Icon(c, iconExternalOpen).Size(11, 11).TextColor(toUIColor(pal.Accent))
				})
				if openBtn.Clicked() {
					openPath = file.Path
				}
			}

			ui.Text(c, displayLetter).Width(14).Shrink(0).FontSize(11.5).FontWeight(700).
				Font("monospace").TextAlign(ui.Center).TextColor(toUIColor(statusCol))
		})

		if row.Clicked() && openPath == "" {
			chosen := file
			inspectFile = &chosen
		}
	}

	if openPath != "" {
		a.OpenGitFileInEditor(openPath)
	} else if inspectFile != nil {
		a.InspectWorkingTreeFile(*inspectFile, staged)
	}
}

func (a *App) renderGitEmptyState(c *ui.Context, pal theme.Palette, title, hint string, showOpenBtn bool) {
	tr := i18n.T()
	ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Padding(24, 14, 48, 14).Gap(10).Children(func() {
		ui.Icon(c, iconRailGit).Size(34, 34).TextColor(toUIColor(pal.EditorMuted.WithAlpha(150)))
		ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(toUIColor(pal.EditorFg)).TextAlign(ui.Center)
		if hint != "" {
			ui.Text(c, hint).FontSize(12).TextColor(toUIColor(pal.EditorMuted)).TextAlign(ui.Center)
		}
		if showOpenBtn {
			openBtn := ui.PrimaryButton(c, tr.Sidebar.OpenFolderAction).Padding(5, 14).Radius(5)
			if openBtn.Clicked() {
				a.PromptOpenFolder()
			}
		}
	})
}

func splitWorkingTreeChanges(files []gitgraph.FileChange) (staged []gitgraph.FileChange, unstaged []gitgraph.FileChange) {
	for _, f := range files {
		if f.Staged {
			staged = append(staged, f)
		}
		if f.Unstaged || f.Status == "?" || !f.Staged {
			unstaged = append(unstaged, f)
		}
	}
	return staged, unstaged
}
