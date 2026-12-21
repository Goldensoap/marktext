package app

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/gitgraph"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
)

const (
	mainGitRowHeight   float32 = 26
	mainGitLaneSpacing float32 = 14
	mainGitMinGraphW   float32 = 64
	mainGitMaxGraphW   float32 = 220
	mainGitDateColW    float32 = 122
	mainGitAuthorColW  float32 = 124
	mainGitCommitColW  float32 = 76
	diffRowHeight      float32 = 20
)

func (a *App) renderMainGitGraph(c *ui.Context, pal theme.Palette) {
	tr := i18n.T().GitGraph
	a.EnsureGitGraphLoaded()

	ui.Column(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).
		Background(toUIColor(pal.EditorBg)).Children(func() {
		a.renderMainGitToolbar(c, pal)

		switch a.Git.Status {
		case gitStatusNoFolder:
			a.renderGitEmptyState(c, pal, tr.NoFolderTitle, tr.NoFolderHint, true)
			return
		case gitStatusNotRepo:
			a.renderGitEmptyState(c, pal, tr.NotRepoTitle, tr.NotRepoHint, false)
			return
		case gitStatusNoGit:
			a.renderGitEmptyState(c, pal, tr.GitMissingTitle, tr.GitMissingHint, false)
			return
		case gitStatusError:
			a.renderGitEmptyState(c, pal, tr.Title, a.Git.ErrorMsg, false)
			return
		case gitStatusLoading, gitStatusIdle:
			if a.Git.Snapshot == nil {
				ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
					ui.Text(c, tr.Loading).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
				})
				return
			}
		}

		snap := a.Git.Snapshot
		if snap == nil {
			return
		}
		if len(snap.Commits) == 0 {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.EmptyRepo).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}

		commits, layout := a.visibleGitCommits()
		if a.Git.SelectedHash != "" {
			ui.SplitVerticalPercent(c, &a.Git.MainSplitPercent, func() {
				a.renderMainGitGraphTable(c, pal, snap, commits, layout)
			}, func() {
				a.renderMainGitDetailPane(c, pal)
			}).SplitReset(56).SplitGap(0).SplitLimits(ui.SplitLimits{
				FirstMin:  160,
				SecondMin: 180,
			}).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)
			return
		}

		a.renderMainGitGraphTable(c, pal, snap, commits, layout)
		ui.Row(c).Height(28).AlignSelf(ui.Stretch).Padding(0, 14).AlignItems(ui.Center).
			Background(toUIColor(pal.SidebarBg)).
			BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
			ui.Text(c, tr.SelectCommitHint).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
		})
	})
}

func (a *App) renderMainGitToolbar(c *ui.Context, pal theme.Palette) {
	tr := i18n.T().GitGraph
	snap := a.Git.Snapshot

	ui.Row(c).Height(42).AlignSelf(ui.Stretch).Padding(0, 14).Gap(8).AlignItems(ui.Center).
		Background(toUIColor(pal.ToolbarBg)).
		BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
		// Return to Markdown editor button.
		backBtn := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(5).Gap(5).
			AlignItems(ui.Center).Border(1, toUIColor(pal.Border)).
			Label(tr.BackToEditor).Cursor(ui.CursorPointer)
		if backBtn.Hovered() {
			backBtn.Background(toUIColor(pal.SidebarHover))
		}
		backBtn.Children(func() {
			ui.Icon(c, iconArrowLeft).Size(13, 13).TextColor(toUIColor(pal.EditorFg))
			ui.Text(c, tr.BackToEditor).FontSize(12).FontWeight(500).SingleLine().TextColor(toUIColor(pal.EditorFg))
		})
		if backBtn.Clicked() {
			a.ActionCloseExpandedGitGraph()
		}

		ui.Box(c).Width(1).Height(18).Background(toUIColor(pal.Border))

		// Repository title, active HEAD indicator, and read-only tag.
		repoTitle := tr.Title
		if snap != nil && snap.RepoName != "" {
			repoTitle = snap.RepoName
		}
		ui.Text(c, tr.RepoLabel).FontSize(11.5).SingleLine().TextColor(toUIColor(pal.EditorMuted))
		ui.Row(c).Height(26).Padding(0, 8).Radius(5).Gap(5).AlignItems(ui.Center).
			Background(toUIColor(pal.InputBg)).Border(1, toUIColor(pal.Border)).Children(func() {
			ui.Icon(c, iconRailGit).Size(13, 13).TextColor(toUIColor(pal.Accent))
			ui.Text(c, repoTitle).FontSize(12).FontWeight(600).SingleLine().TextColor(toUIColor(pal.EditorFg))
		})

		ui.Box(c).Padding(2, 6).Radius(4).Background(toUIColor(pal.SidebarHover)).
			Border(1, toUIColor(pal.Border)).Children(func() {
			ui.Text(c, tr.ReadOnlyBadge).FontSize(10.5).SingleLine().TextColor(toUIColor(pal.EditorMuted))
		})

		if snap != nil {
			// Branch filter select.
			ui.Text(c, tr.BranchesLabel).FontSize(11.5).SingleLine().TextColor(toUIColor(pal.EditorMuted))
			labels, refByLabel, labelByRef := buildBranchSelectOptions(snap)
			selectedBranch := labelByRef[a.Git.BranchFilter]
			if selectedBranch == "" {
				selectedBranch = tr.AllBranches
			}
			sel := ui.Select(c, &selectedBranch, labels).Width(156).Label(tr.AllBranches)
			if sel.Changed() {
				a.Git.BranchFilter = refByLabel[selectedBranch]
				a.Git.Limit = gitGraphInitialLimit
				a.RefreshGitGraph()
			}

			// Show Remote Branches checkbox matching VS Code Git Graph toolbar.
			if a.Git.BranchFilter == "" {
				cb := ui.Checkbox(c, &a.Git.IncludeRemotes, tr.ShowRemoteBranches)
				if cb.Changed() {
					a.RefreshGitGraph()
				}
			}

			// Search box.
			searchBox := ui.Row(c).Width(200).Height(26).Padding(0, 8).Radius(5).Gap(6).
				AlignItems(ui.Center).Background(toUIColor(pal.InputBg)).
				Border(1, toUIColor(pal.Border))
			searchBox.Children(func() {
				ui.Icon(c, iconRailSearch).Size(12, 12).TextColor(toUIColor(pal.Icon))
				in := ui.TextInputBase(c, &a.Git.SearchQuery).Grow(1).MinWidth(0).
					FontSize(12).TextColor(toUIColor(pal.EditorFg)).
					Placeholder(tr.SearchPlaceholder).
					PlaceholderColor(toUIColor(pal.EditorMuted)).
					Label(tr.SearchPlaceholder)
				if in.Focused() {
					searchBox.BorderColor(toUIColor(pal.Accent))
				}
			})
		}

		ui.Spacer(c)

		if snap != nil {
			commits, _ := a.visibleGitCommits()
			countText := fmt.Sprintf(tr.CommitsCount, len(commits))
			if a.Git.SearchQuery != "" {
				countText = fmt.Sprintf(tr.FilteredCount, len(commits), len(snap.Commits))
			}
			ui.Text(c, countText).FontSize(11).SingleLine().FontFeatures("tnum").TextColor(toUIColor(pal.EditorMuted))
		}

		refreshBtn := ui.ButtonBase(c).Size(26, 26).Radius(5).Center().
			Tooltip(tr.Refresh).Label(tr.Refresh).Cursor(ui.CursorPointer)
		if refreshBtn.Hovered() {
			refreshBtn.Background(toUIColor(pal.SidebarHover))
		}
		refreshBtn.Children(func() {
			ui.Icon(c, iconRefresh).Size(14, 14).TextColor(toUIColor(pal.Icon))
		})
		if refreshBtn.Clicked() {
			a.RefreshGitGraph()
		}
	})
}

func (a *App) renderMainGitGraphTable(c *ui.Context, pal theme.Palette, snap *gitgraph.Snapshot, commits []gitgraph.Commit, layout gitgraph.GraphLayout) {
	tr := i18n.T().GitGraph
	graphW := graphColumnWidth(layout.MaxCols, mainGitLaneSpacing, mainGitMinGraphW, mainGitMaxGraphW)

	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).Children(func() {
		// Table header row mirroring VS Code Git Graph columns.
		ui.Row(c).Height(28).AlignSelf(ui.Stretch).Padding(0, 14, 0, 4).Gap(8).
			AlignItems(ui.Center).Background(toUIColor(pal.TableHeaderBg)).
			BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
			ui.Text(c, tr.ColGraph).Width(graphW).Padding(0, 0, 0, 8).FontSize(11).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, tr.ColDescription).Grow(1).MinWidth(0).FontSize(11).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, tr.ColDate).Width(mainGitDateColW).FontSize(11).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, tr.ColAuthor).Width(mainGitAuthorColW).FontSize(11).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, tr.ColCommit).Width(mainGitCommitColW).FontSize(11).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
		})

		if len(commits) == 0 {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.NoMatchingCommits).FontSize(13).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}

		selectedIdx := indexOfCommitHash(commits, a.Git.SelectedHash)
		a.Git.MainList.Selected = &selectedIdx
		a.Git.MainList.Key = func(i int) any { return commits[i].Hash }
		a.Git.MainList.Label = func(i int) string { return commitDisplaySubject(commits[i]) }
		a.Git.MainList.SelectionColor = toUIColor(pal.SidebarActive)
		a.Git.MainList.KeepAccent = true

		list := ui.List(c, &a.Git.MainList, len(commits)).Rows(func(lr ui.ListRow) {
			i := lr.Index
			commit := commits[i]
			rowLayout := layout.Rows[i]
			isSelected := lr.Selected()

			bgRGBA := pal.EditorBg
			if isSelected {
				bgRGBA = blendOver(pal.SidebarActive, pal.EditorBg)
			} else if lr.Hovered() {
				bgRGBA = blendOver(pal.SidebarHover, pal.EditorBg)
			}
			rowBg := toUIColor(bgRGBA)

			row := ui.Row(lr.Context).Height(mainGitRowHeight).AlignSelf(ui.Stretch).
				Padding(0, 14, 0, 4).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
			if isSelected {
				row.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2.5, H: r.H}, toUIColor(pal.Accent), 0)
				})
			}
			row.ContextMenu(func(m *ui.Menu) {
				a.populateCommitContextMenu(m, commit, false)
			})
			row.Children(func() {
				// 1. GPU-rendered commit swimlane slice.
				ui.Box(lr.Context).Width(graphW).Height(mainGitRowHeight).Shrink(0).
					Draw(func(p *ui.Painter, r ui.Rect) {
						drawGraphRow(p, r, rowLayout, mainGitLaneSpacing, rowBg, pal)
					})

				// 2. Ref capsules + commit subject.
				ui.Row(lr.Context).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Center).Clip().Children(func() {
					renderCommitRefPills(lr.Context, pal, commit, rowLayout.NodeColor, 4)
					subject := commitDisplaySubject(commit)
					subCol := toUIColor(pal.EditorFg)
					if commit.IsUncommitted {
						subCol = toUIColor(pal.Accent)
					}
					lbl := ui.Text(lr.Context, subject).FontSize(12.5).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).TextColor(subCol)
					if commit.IsHead || commit.IsUncommitted {
						lbl.FontWeight(600)
					}
				})

				// 3. Formatted timestamp matching VS Code Git Graph's aligned date column.
				dateStr := formatCommitTableDate(commit.AuthorDate)
				ui.Text(lr.Context, dateStr).Width(mainGitDateColW).Shrink(0).FontSize(11.5).
					SingleLine().Ellipsis("…").FontFeatures("tnum").TextColor(toUIColor(pal.EditorMuted))

				// 4. Author.
				authorStr := commit.AuthorName
				ui.Text(lr.Context, authorStr).Width(mainGitAuthorColW).Shrink(0).FontSize(11.5).
					SingleLine().Ellipsis("…").TextColor(toUIColor(pal.EditorMuted))

				// 5. Monospace short commit hash.
				hashCol := toUIColor(pal.EditorMuted)
				if isSelected {
					hashCol = toUIColor(pal.Accent)
				}
				ui.Text(lr.Context, commit.ShortHash).Width(mainGitCommitColW).Shrink(0).FontSize(11.5).
					Font("monospace").SingleLine().TextColor(hashCol)
			})
		}).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)

		if list.Changed() && selectedIdx >= 0 && selectedIdx < len(commits) {
			a.SelectGitCommit(commits[selectedIdx].Hash)
		}

		if snap.HasMore && a.Git.SearchQuery == "" {
			ui.Row(c).Height(30).AlignSelf(ui.Stretch).Justify(ui.Center).AlignItems(ui.Center).
				BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
				moreBtn := ui.ButtonBase(c).Padding(3, 12).Radius(4).Cursor(ui.CursorPointer)
				if moreBtn.Hovered() {
					moreBtn.Background(toUIColor(pal.SidebarHover))
				}
				moreBtn.Children(func() {
					ui.Text(c, tr.LoadMore).FontSize(12).FontWeight(500).TextColor(toUIColor(pal.Accent))
				})
				if moreBtn.Clicked() {
					a.LoadMoreGitCommits()
				}
			})
		}
	})
}

func (a *App) renderMainGitDetailPane(c *ui.Context, pal theme.Palette) {
	tr := i18n.T().GitGraph
	detail := a.Git.Detail

	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).
		BorderWidth(1, 0, 0, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
		// Detail pane header strip.
		ui.Row(c).Height(34).AlignSelf(ui.Stretch).Padding(0, 12).Gap(8).AlignItems(ui.Center).
			Background(toUIColor(pal.TableHeaderBg)).
			BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
			title := tr.CommitDetails
			if detail != nil {
				if detail.IsUncommitted {
					title = fmt.Sprintf(tr.UncommittedChanges, len(detail.Files))
				} else if detail.Subject != "" {
					title = detail.Subject
				}
			}
			ui.Text(c, title).FontSize(12.5).FontWeight(600).SingleLine().Ellipsis("…").
				Grow(1).MinWidth(0).TextColor(toUIColor(pal.EditorFg))

			if detail != nil && !detail.IsUncommitted {
				hashBtn := ui.ButtonBase(c).Padding(2, 7).Radius(4).Gap(4).AlignItems(ui.Center).
					Background(toUIColor(pal.SidebarHover)).Border(1, toUIColor(pal.Border)).
					Tooltip(tr.CopyHash).Label(tr.CopyHash).Cursor(ui.CursorPointer)
				hashBtn.Children(func() {
					ui.Text(c, detail.ShortHash).FontSize(11).Font("monospace").TextColor(toUIColor(pal.Accent))
					ui.Icon(c, iconCopy).Size(11, 11).TextColor(toUIColor(pal.Icon))
				})
				if hashBtn.Clicked() {
					a.CopyGitText(detail.Hash)
				}
			}

			if detail != nil && (detail.TotalAdditions > 0 || detail.TotalDeletions > 0) {
				ui.Text(c, fmt.Sprintf("+%d", detail.TotalAdditions)).FontSize(11.5).Font("monospace").
					FontWeight(600).TextColor(toUIColor(pal.Success))
				ui.Text(c, fmt.Sprintf("-%d", detail.TotalDeletions)).FontSize(11.5).Font("monospace").
					FontWeight(600).TextColor(toUIColor(pal.Danger))
			}

			closeBtn := ui.ButtonBase(c).Size(22, 22).Radius(4).Center().
				Tooltip(i18n.T().Editor.CloseBar).Label(i18n.T().Editor.CloseBar).Cursor(ui.CursorPointer)
			if closeBtn.Hovered() {
				closeBtn.Background(toUIColor(pal.SidebarHover))
			}
			closeBtn.Children(func() {
				ui.Icon(c, iconClose).Size(12, 12).TextColor(toUIColor(pal.EditorMuted))
			})
			if closeBtn.Clicked() {
				a.ClearGitSelection()
			}
		})

		if a.Git.DetailLoading {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.LoadingDetail).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}
		if a.Git.DetailError != "" {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Padding(16).Children(func() {
				ui.Text(c, a.Git.DetailError).FontSize(12).TextColor(toUIColor(pal.Danger))
			})
			return
		}
		if detail == nil {
			return
		}

		ui.Split(c, &a.Git.DetailFilesWidth, func() {
			a.renderMainGitDetailFilesColumn(c, pal, detail)
		}, func() {
			a.renderMainGitDiffViewer(c, pal, detail)
		}).SplitReset(290).SplitGap(0).SplitLimits(ui.SplitLimits{
			FirstMin:  210,
			FirstMax:  480,
			SecondMin: 280,
		}).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)
	})
}

func (a *App) renderMainGitDetailFilesColumn(c *ui.Context, pal theme.Palette, detail *gitgraph.CommitDetail) {
	tr := i18n.T().GitGraph

	ui.Column(c).Fill().Background(toUIColor(pal.SidebarBg)).
		BorderWidth(0, 1, 0, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).AlignSelf(ui.Stretch).Children(func() {
			ui.Column(c).AlignSelf(ui.Stretch).Padding(10, 10, 14, 10).Gap(8).Children(func() {
				if !detail.IsUncommitted {
					a.renderCommitMetadataCard(c, pal, detail)
				}

				ui.Row(c).AlignSelf(ui.Stretch).Padding(2, 2, 0, 2).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf(tr.ChangedFiles, len(detail.Files))).FontSize(11).FontWeight(600).
						TextColor(toUIColor(pal.EditorMuted)).Grow(1)
				})

				var selectedFile *gitgraph.FileChange
				var openPath string
				for i, f := range detail.Files {
					file := f
					active := a.Git.SelectedFile == file.Path
					row := ui.Row(c.Key(i)).AlignSelf(ui.Stretch).Padding(5, 6).Radius(5).Gap(6).
						AlignItems(ui.Center).Cursor(ui.CursorPointer)
					if active {
						row.Background(toUIColor(pal.SidebarActive))
						row.DrawOver(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X, Y: r.Y + 3, W: 2, H: r.H - 6}, toUIColor(pal.Accent), 0)
						})
					} else if row.Hovered() {
						row.Background(toUIColor(pal.SidebarHover))
					}
					rowHovered := row.Hovered()
					row.Children(func() {
						renderFileStatusBadge(c, pal, file.Status)

						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							nameCol := toUIColor(pal.EditorFg)
							if active {
								nameCol = toUIColor(pal.Accent)
							}
							ui.Text(c, filepath.Base(file.Path)).FontSize(12).FontWeight(500).
								SingleLine().Ellipsis("…").TextColor(nameCol)
							dir := filepath.Dir(filepath.FromSlash(file.Path))
							if dir != "." && dir != "" {
								ui.Text(c, filepath.ToSlash(dir)).FontSize(10.5).SingleLine().
									TruncateMiddle().TextColor(toUIColor(pal.EditorMuted))
							}
						})

						if detail.IsUncommitted {
							a.renderWorkingTreeFileTag(c, pal, file)
						}
						if file.Additions > 0 {
							ui.Text(c, fmt.Sprintf("+%d", file.Additions)).FontSize(10.5).Font("monospace").
								TextColor(toUIColor(pal.Success))
						}
						if file.Deletions > 0 {
							ui.Text(c, fmt.Sprintf("-%d", file.Deletions)).FontSize(10.5).Font("monospace").
								TextColor(toUIColor(pal.Danger))
						}
						if (rowHovered || active) && file.Status != "D" {
							openBtn := ui.ButtonBase(c).Size(20, 20).Radius(4).Center().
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
					})
					if row.Clicked() && openPath == "" {
						chosen := file
						selectedFile = &chosen
					}
				}
				if openPath != "" {
					a.OpenGitFileInEditor(openPath)
				} else if selectedFile != nil {
					a.SelectGitFile(*selectedFile)
				}
			})
		})
	})
}

func (a *App) renderCommitMetadataCard(c *ui.Context, pal theme.Palette, detail *gitgraph.CommitDetail) {
	tr := i18n.T().GitGraph

	metaLine := func(label, value string) {
		ui.Row(c).AlignSelf(ui.Stretch).Gap(6).AlignItems(ui.Start).Children(func() {
			ui.Text(c, label).Width(50).Shrink(0).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
			ui.Text(c, value).Grow(1).MinWidth(0).FontSize(11.5).TextColor(toUIColor(pal.EditorFg))
		})
	}

	ui.Column(c).AlignSelf(ui.Stretch).Padding(8, 10).Radius(6).Gap(5).
		Background(toUIColor(pal.EditorBg)).Border(1, toUIColor(pal.Border)).Children(func() {
		authorVal := detail.AuthorName
		if detail.AuthorEmail != "" {
			authorVal += " <" + detail.AuthorEmail + ">"
		}
		metaLine(tr.AuthorLabel, authorVal)
		metaLine(tr.ColDate, formatCommitFullDate(detail.AuthorDate))

		if detail.CommitterName != "" && (detail.CommitterName != detail.AuthorName || detail.CommitterEmail != detail.AuthorEmail) {
			committerVal := detail.CommitterName
			if detail.CommitterEmail != "" {
				committerVal += " <" + detail.CommitterEmail + ">"
			}
			metaLine(tr.CommitterLabel, committerVal)
		}

		if len(detail.Parents) > 0 {
			ui.Row(c).AlignSelf(ui.Stretch).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr.ParentsLabel).Width(50).Shrink(0).FontSize(11).TextColor(toUIColor(pal.EditorMuted))
				ui.Row(c).Grow(1).Gap(4).Wrap().Children(func() {
					for i, pHash := range detail.Parents {
						target := pHash
						short := target
						if len(short) > 7 {
							short = short[:7]
						}
						btn := ui.ButtonBase(c.Key(i)).Padding(1, 5).Radius(3).
							Background(toUIColor(pal.AccentSoft)).Cursor(ui.CursorPointer)
						btn.Children(func() {
							ui.Text(c, short).FontSize(10.5).Font("monospace").TextColor(toUIColor(pal.Accent))
						})
						if btn.Clicked() {
							a.JumpToGitCommit(target)
						}
					}
				})
			})
		}

		if detail.Body != "" {
			ui.Box(c).Height(1).AlignSelf(ui.Stretch).Margin(3, 0).Background(toUIColor(pal.Border))
			ui.Text(c, detail.Body).FontSize(11.5).LineHeight(1.45).TextColor(toUIColor(pal.EditorFg))
		}
	})
}

func (a *App) renderWorkingTreeFileTag(c *ui.Context, pal theme.Palette, file gitgraph.FileChange) {
	tr := i18n.T().GitGraph
	var label string
	switch {
	case file.Status == "?":
		label = tr.UntrackedBadge
	case file.Staged && !file.Unstaged:
		label = tr.StagedBadge
	case file.Unstaged:
		label = tr.UnstagedBadge
	default:
		return
	}
	ui.Box(c).Padding(1, 4).Radius(3).Background(toUIColor(pal.SidebarHover)).Children(func() {
		ui.Text(c, label).FontSize(9.5).SingleLine().TextColor(toUIColor(pal.EditorMuted))
	})
}

func (a *App) renderMainGitDiffViewer(c *ui.Context, pal theme.Palette, detail *gitgraph.CommitDetail) {
	tr := i18n.T().GitGraph

	var activeFile *gitgraph.FileChange
	for i := range detail.Files {
		if detail.Files[i].Path == a.Git.SelectedFile {
			activeFile = &detail.Files[i]
			break
		}
	}

	ui.Column(c).Fill().Background(toUIColor(pal.EditorBg)).Children(func() {
		if activeFile == nil {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.NoFileSelected).FontSize(12.5).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}

		// File diff header bar.
		ui.Row(c).Height(32).AlignSelf(ui.Stretch).Padding(0, 12).Gap(8).AlignItems(ui.Center).
			Background(toUIColor(pal.CodeBlockBg)).
			BorderWidth(0, 0, 1, 0).BorderColor(toUIColor(pal.Border)).Children(func() {
			renderFileStatusBadge(c, pal, activeFile.Status)
			pathLabel := activeFile.Path
			if activeFile.OldPath != "" && activeFile.OldPath != activeFile.Path {
				pathLabel = activeFile.OldPath + " → " + activeFile.Path
			}
			ui.Text(c, pathLabel).FontSize(12).Font("monospace").SingleLine().TruncateMiddle().
				Grow(1).MinWidth(0).TextColor(toUIColor(pal.EditorFg))

			if detail.IsUncommitted && a.Git.SelectedDiffScope != gitDiffScopeCombined {
				scopeLabel := tr.UnstagedBadge
				if a.Git.SelectedDiffScope == gitDiffScopeStaged {
					scopeLabel = tr.StagedBadge
				} else if activeFile.Status == "?" || activeFile.UnstagedStatus == "?" {
					scopeLabel = tr.UntrackedBadge
				}
				ui.Box(c).Padding(2, 6).Radius(4).Background(toUIColor(pal.AccentSoft)).Children(func() {
					ui.Text(c, scopeLabel).FontSize(10.5).FontWeight(500).SingleLine().TextColor(toUIColor(pal.Accent))
				})
			}

			wrapBtn := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(4).AlignItems(ui.Center).
				Label(tr.WrapLines).Cursor(ui.CursorPointer)
			if a.Git.DiffWrap {
				wrapBtn.Background(toUIColor(pal.AccentSoft)).Border(1, toUIColor(pal.Accent.WithAlpha(120)))
			} else {
				wrapBtn.Border(1, toUIColor(pal.Border))
				if wrapBtn.Hovered() {
					wrapBtn.Background(toUIColor(pal.SidebarHover))
				}
			}
			wrapFg := toUIColor(pal.EditorMuted)
			if a.Git.DiffWrap {
				wrapFg = toUIColor(pal.Accent)
			}
			wrapBtn.Children(func() {
				ui.Text(c, tr.WrapLines).FontSize(11).SingleLine().TextColor(wrapFg)
			})
			if wrapBtn.Clicked() {
				a.Git.DiffWrap = !a.Git.DiffWrap
			}

			if activeFile.Status != "D" {
				openBtn := ui.ButtonBase(c).Height(22).Padding(0, 8).Radius(4).Gap(4).
					AlignItems(ui.Center).Border(1, toUIColor(pal.Border)).
					Label(tr.OpenFileInEditor).Cursor(ui.CursorPointer)
				if openBtn.Hovered() {
					openBtn.Background(toUIColor(pal.SidebarHover))
				}
				openBtn.Children(func() {
					ui.Icon(c, iconExternalOpen).Size(11, 11).TextColor(toUIColor(pal.Accent))
					ui.Text(c, tr.OpenFileInEditor).FontSize(11).SingleLine().TextColor(toUIColor(pal.EditorFg))
				})
				if openBtn.Clicked() {
					a.OpenGitFileInEditor(activeFile.Path)
				}
			}
		})

		if a.Git.DiffLoading {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.LoadingDiff).FontSize(12).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}
		if a.Git.DiffError != "" {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Padding(16).Children(func() {
				ui.Text(c, a.Git.DiffError).FontSize(12).TextColor(toUIColor(pal.Danger))
			})
			return
		}
		diff := a.Git.Diff
		if diff == nil {
			return
		}
		if diff.Binary {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.BinaryFile).FontSize(12.5).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}
		if len(diff.Lines) == 0 {
			ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Center().Children(func() {
				ui.Text(c, tr.EmptyDiff).FontSize(12.5).TextColor(toUIColor(pal.EditorMuted))
			})
			return
		}

		if diff.Truncated {
			ui.Row(c).AlignSelf(ui.Stretch).Padding(4, 12).Background(toUIColor(pal.AccentSoft)).Children(func() {
				ui.Text(c, fmt.Sprintf(tr.DiffTruncated, len(diff.Lines))).FontSize(11).TextColor(toUIColor(pal.Accent))
			})
		}

		addBg, delBg, hunkBg := diffTintColors(pal)

		a.Git.DiffList.Selected = nil
		a.Git.DiffList.Key = func(i int) any { return i }

		ui.List(c, &a.Git.DiffList, len(diff.Lines), func(i int) {
			dl := diff.Lines[i]
			row := ui.Row(c).MinHeight(diffRowHeight).AlignSelf(ui.Stretch).AlignItems(ui.Start).
				Padding(2, 0, 2, 0).Clip()
			var prefix string
			prefixCol := toUIColor(pal.EditorMuted)
			textCol := toUIColor(pal.EditorFg)

			switch dl.Kind {
			case gitgraph.DiffAdd:
				row.Background(addBg)
				prefix = "+"
				prefixCol = toUIColor(pal.Success)
			case gitgraph.DiffDel:
				row.Background(delBg)
				prefix = "-"
				prefixCol = toUIColor(pal.Danger)
			case gitgraph.DiffHunk:
				row.Background(hunkBg)
				textCol = toUIColor(pal.Accent)
			case gitgraph.DiffMeta:
				row.Background(toUIColor(pal.CodeBlockBg))
				textCol = toUIColor(pal.EditorMuted)
			default:
				prefix = " "
			}

			row.Children(func() {
				oldStr := formatLineNum(dl.OldNum)
				newStr := formatLineNum(dl.NewNum)

				ui.Text(c, oldStr).Width(40).Shrink(0).Padding(0, 6, 0, 4).FontSize(11).
					Font("monospace").FontFeatures("tnum").TextAlign(ui.End).
					TextColor(toUIColor(pal.EditorMuted.WithAlpha(165)))
				ui.Text(c, newStr).Width(40).Shrink(0).Padding(0, 6, 0, 0).FontSize(11).
					Font("monospace").FontFeatures("tnum").TextAlign(ui.End).
					TextColor(toUIColor(pal.EditorMuted.WithAlpha(165)))

				ui.Box(c).Width(1).AlignSelf(ui.Stretch).Background(toUIColor(pal.Border.WithAlpha(140)))

				ui.Text(c, prefix).Width(18).Shrink(0).FontSize(12).Font("monospace").FontWeight(600).
					TextAlign(ui.Center).TextColor(prefixCol)
				codeTxt := ui.Text(c, dl.Text).Grow(1).MinWidth(0).Padding(0, 12, 0, 0).FontSize(12).
					Font("monospace").TextColor(textCol)
				if !a.Git.DiffWrap {
					codeTxt.SingleLine()
				}
			})
		}).Grow(1).MinHeight(0).AlignSelf(ui.Stretch)
	})
}

func diffTintColors(pal theme.Palette) (addBg, delBg, hunkBg ui.Color) {
	if pal.IsDark {
		return ui.RGBA(46, 160, 67, 0.18),
			ui.RGBA(248, 81, 73, 0.18),
			toUIColor(pal.AccentSoft)
	}
	return ui.RGBA(46, 160, 67, 0.14),
		ui.RGBA(248, 81, 73, 0.13),
		toUIColor(pal.AccentSoft)
}

func formatLineNum(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}
