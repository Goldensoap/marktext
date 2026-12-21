package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/gitgraph"
	"github.com/marktext/marktext/internal/i18n"
	"github.com/marktext/marktext/internal/theme"
)

var (
	gitLaneColorsLight = [gitgraph.LaneColorCount]theme.RGBA{
		theme.Hex(0x0085D9), // Blue
		theme.Hex(0x8E44AD), // Purple
		theme.Hex(0x1E9E56), // Green
		theme.Hex(0xD96B16), // Orange
		theme.Hex(0xD4387A), // Magenta
		theme.Hex(0x0D949E), // Teal
		theme.Hex(0xB8860B), // Gold
		theme.Hex(0xD13B3B), // Crimson
	}
	gitLaneColorsDark = [gitgraph.LaneColorCount]theme.RGBA{
		theme.Hex(0x4DA6FF), // Sky Blue
		theme.Hex(0xC586FF), // Lavender
		theme.Hex(0x5FD38D), // Mint Green
		theme.Hex(0xFF9E57), // Warm Orange
		theme.Hex(0xFF6FA8), // Rose Pink
		theme.Hex(0x4DD4DF), // Cyan
		theme.Hex(0xF2C94C), // Amber
		theme.Hex(0xFF6B6B), // Coral Red
	}
)

func gitLaneRGBA(pal theme.Palette, colorIdx int) theme.RGBA {
	idx := ((colorIdx % gitgraph.LaneColorCount) + gitgraph.LaneColorCount) % gitgraph.LaneColorCount
	if pal.IsDark {
		return gitLaneColorsDark[idx]
	}
	return gitLaneColorsLight[idx]
}

// blendOver alpha-composites fg over an opaque bg so hollow commit rings and
// halos mask rails behind them while matching translucent row highlights.
func blendOver(fg, bg theme.RGBA) theme.RGBA {
	if fg.A == 0xFF {
		return fg
	}
	if fg.A == 0 {
		return bg
	}
	a := uint32(fg.A)
	inv := 255 - a
	return theme.RGBA{
		R: uint8((uint32(fg.R)*a + uint32(bg.R)*inv + 127) / 255),
		G: uint8((uint32(fg.G)*a + uint32(bg.G)*inv + 127) / 255),
		B: uint8((uint32(fg.B)*a + uint32(bg.B)*inv + 127) / 255),
		A: 0xFF,
	}
}

// graphColumnWidth computes the DIP width reserved for the swimlane graph cell.
func graphColumnWidth(maxCols int, laneSpacing float32, minW, maxW float32) float32 {
	if maxCols < 1 {
		maxCols = 1
	}
	w := float32(maxCols)*laneSpacing + 24
	if w < minW {
		return minW
	}
	if w > maxW {
		return maxW
	}
	return w
}

// drawGraphRow paints one row slice of the commit swimlane graph onto the GPU.
// Cross-row segments overshoot row bounds by 0.5 DIP inside a strict row clip
// so adjacent virtualized rows meet with zero subpixel seam on HiDPI screens.
func drawGraphRow(p *ui.Painter, r ui.Rect, row gitgraph.RowLayout, laneSpacing float32, rowBg ui.Color, pal theme.Palette) {
	if r.W <= 0 || r.H <= 0 {
		return
	}

	leftPad := float32(16)
	yTop := r.Y
	yMid := r.Y + r.H*0.5
	yBot := r.Y + r.H
	const strokeW float32 = 2.0

	colX := func(col int) float32 {
		return r.X + leftPad + float32(col)*laneSpacing
	}

	p.Clip(r, 0, func() {
		// 1. Pass-through vertical rails behind this commit row.
		for _, seg := range row.PassThrough {
			x := colX(seg.FromCol)
			col := toUIColor(gitLaneRGBA(pal, seg.Color))
			if seg.Dashed {
				col = toUIColor(pal.EditorMuted)
			}
			strokeVerticalSegment(p, x, yTop-0.5, yBot+0.5, strokeW, col, seg.Dashed)
		}

		// 2. Incoming segments from top edge down to the commit dot center.
		for _, seg := range row.TopSegments {
			x0 := colX(seg.FromCol)
			x1 := colX(seg.ToCol)
			col := toUIColor(gitLaneRGBA(pal, seg.Color))
			if seg.Dashed {
				col = toUIColor(pal.EditorMuted)
			}
			if seg.FromCol == seg.ToCol {
				strokeVerticalSegment(p, x0, yTop-0.5, yMid, strokeW, col, seg.Dashed)
				continue
			}
			var path ui.Path
			path.Cap(ui.RoundCap)
			if seg.Dashed {
				path.Dash(0, 3, 2.5)
			}
			// Enter vertically at top edge (C1 smooth with row above) and curve
			// horizontally into the target commit center.
			path.MoveTo(x0, yTop-0.5)
			path.CubeTo(x0, yTop+0.6*(yMid-yTop), x0+0.4*(x1-x0), yMid, x1, yMid)
			p.StrokePath(&path, strokeW, col)
		}

		// 3. Outgoing segments from commit dot center down to the bottom edge.
		for _, seg := range row.BottomSegments {
			x0 := colX(seg.FromCol)
			x1 := colX(seg.ToCol)
			col := toUIColor(gitLaneRGBA(pal, seg.Color))
			if seg.Dashed {
				col = toUIColor(pal.EditorMuted)
			}
			if seg.FromCol == seg.ToCol {
				strokeVerticalSegment(p, x0, yMid, yBot+0.5, strokeW, col, seg.Dashed)
				continue
			}
			var path ui.Path
			path.Cap(ui.RoundCap)
			if seg.Dashed {
				path.Dash(0, 3, 2.5)
			}
			// Depart horizontally from commit center and turn vertical at bottom
			// edge to join the next row seamlessly.
			path.MoveTo(x0, yMid)
			path.CubeTo(x0+0.6*(x1-x0), yMid, x1, yMid+0.4*(yBot-yMid), x1, yBot+0.5)
			p.StrokePath(&path, strokeW, col)
		}

		// 4. Commit node marker painted above all connecting rails.
		nx := colX(row.NodeCol)
		nodeCol := toUIColor(gitLaneRGBA(pal, row.NodeColor))

		// Subtle background halo separates the node cleanly from tight lanes.
		var halo ui.Path
		halo.Circle(nx, yMid, 5.4)
		p.FillPath(&halo, rowBg)

		switch {
		case row.IsUncommitted:
			var ring ui.Path
			ring.Circle(nx, yMid, 4.1)
			p.FillPath(&ring, rowBg)
			p.StrokePath(&ring, 1.8, toUIColor(pal.EditorMuted))
		case row.IsHead:
			var ring ui.Path
			ring.Circle(nx, yMid, 4.5)
			p.FillPath(&ring, rowBg)
			p.StrokePath(&ring, 2.2, nodeCol)
		case row.IsMerge:
			var outer ui.Path
			outer.Circle(nx, yMid, 4.4)
			p.FillPath(&outer, nodeCol)
			var inner ui.Path
			inner.Circle(nx, yMid, 1.9)
			p.FillPath(&inner, rowBg)
		default:
			var dot ui.Path
			dot.Circle(nx, yMid, 3.8)
			p.FillPath(&dot, nodeCol)
		}
	})
}

func strokeVerticalSegment(p *ui.Painter, x, y0, y1, width float32, col ui.Color, dashed bool) {
	if !dashed {
		p.Line(x, y0, x, y1, width, col)
		return
	}
	var path ui.Path
	path.Cap(ui.RoundCap)
	path.Dash(0, 3, 2.5)
	path.MoveTo(x, y0)
	path.LineTo(x, y1)
	p.StrokePath(&path, width, col)
}

func commitDisplaySubject(commit gitgraph.Commit) string {
	if commit.IsUncommitted {
		return fmt.Sprintf(i18n.T().GitGraph.UncommittedChanges, commit.UncommittedCount)
	}
	return commit.Subject
}

// renderCommitRefPills draws compact branch/tag/HEAD capsules matching the
// commit's swimlane color. maxPills limits visible badges in narrow layouts.
func renderCommitRefPills(c *ui.Context, pal theme.Palette, commit gitgraph.Commit, laneColorIdx int, maxPills int) {
	if len(commit.Refs) == 0 {
		return
	}
	limit := len(commit.Refs)
	overflow := 0
	if maxPills > 0 && limit > maxPills {
		overflow = limit - maxPills
		limit = maxPills
	}

	laneRGBA := gitLaneRGBA(pal, laneColorIdx)
	for i := range limit {
		ref := commit.Refs[i]
		renderSingleRefPill(c, pal, ref, laneRGBA)
	}
	if overflow > 0 {
		ui.Row(c).Height(17).Padding(0, 5).Radius(4).AlignItems(ui.Center).
			Background(toUIColor(pal.SidebarHover)).
			Border(1, toUIColor(pal.Border)).Children(func() {
			ui.Text(c, fmt.Sprintf("+%d", overflow)).FontSize(10).FontWeight(600).
				SingleLine().TextColor(toUIColor(pal.EditorMuted))
		})
	}
}

func renderSingleRefPill(c *ui.Context, pal theme.Palette, ref gitgraph.Ref, laneRGBA theme.RGBA) {
	var bg, border, fg theme.RGBA
	var icon *ui.SVG

	switch ref.Kind {
	case gitgraph.RefHead:
		bg = pal.Accent.WithAlpha(42)
		border = pal.Accent
		fg = pal.Accent
		icon = iconGitBranch
	case gitgraph.RefLocalBranch:
		icon = iconGitBranch
		if ref.IsHead {
			bg = laneRGBA.WithAlpha(46)
			border = laneRGBA
			fg = laneRGBA
		} else {
			bg = laneRGBA.WithAlpha(24)
			border = laneRGBA.WithAlpha(150)
			fg = laneRGBA
		}
	case gitgraph.RefRemoteBranch:
		icon = iconGitBranch
		bg = laneRGBA.WithAlpha(16)
		border = pal.Border
		fg = pal.EditorMuted
	case gitgraph.RefTag:
		icon = iconGitTag
		tagBase := theme.Hex(0xC68A12)
		if pal.IsDark {
			tagBase = theme.Hex(0xE5B54D)
		}
		bg = tagBase.WithAlpha(28)
		border = tagBase.WithAlpha(150)
		fg = tagBase
	default:
		bg = pal.SidebarHover
		border = pal.Border
		fg = pal.EditorMuted
	}

	label := ref.Name

	pill := ui.Row(c).Height(18).MaxWidth(180).Padding(0, 6).Radius(4).Gap(4).
		AlignItems(ui.Center).Shrink(0).
		Background(toUIColor(bg)).
		Border(1, toUIColor(border))
	pill.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(10, 10).TextColor(toUIColor(fg))
		}
		txt := ui.Text(c, label).FontSize(10.5).SingleLine().Ellipsis("…").TextColor(toUIColor(fg))
		if ref.IsHead {
			txt.FontWeight(700)
		} else {
			txt.FontWeight(500)
		}
	})
}

func renderFileStatusBadge(c *ui.Context, pal theme.Palette, status string) {
	col := fileStatusColor(pal, status)
	badge := status
	if badge == "" {
		badge = "M"
	}
	if badge == "?" {
		badge = "U"
	}
	ui.Box(c).Size(18, 17).Radius(3).Center().Shrink(0).
		Background(toUIColor(col.WithAlpha(34))).
		Border(1, toUIColor(col.WithAlpha(120))).Children(func() {
		ui.Text(c, badge).FontSize(10).FontWeight(700).Font("monospace").TextColor(toUIColor(col))
	})
}

func fileStatusColor(pal theme.Palette, status string) theme.RGBA {
	switch status {
	case "A", "?":
		return pal.Success
	case "D":
		return pal.Danger
	case "R", "C":
		if pal.IsDark {
			return theme.Hex(0xC586FF)
		}
		return theme.Hex(0x8E44AD)
	case "U":
		if pal.IsDark {
			return theme.Hex(0xFF9E57)
		}
		return theme.Hex(0xD96B16)
	default:
		if pal.IsDark {
			return theme.Hex(0xE2C08D)
		}
		return theme.Hex(0xB87314)
	}
}

func buildBranchSelectOptions(snap *gitgraph.Snapshot) (labels []string, refByLabel map[string]string, labelByRef map[string]string) {
	allLabel := i18n.T().GitGraph.AllBranches
	labels = []string{allLabel}
	refByLabel = map[string]string{allLabel: ""}
	labelByRef = map[string]string{"": allLabel}
	if snap == nil {
		return labels, refByLabel, labelByRef
	}
	for _, b := range snap.Branches {
		lbl := b.Name
		if b.IsHead {
			lbl = "● " + lbl
		}
		if _, exists := refByLabel[lbl]; exists {
			lbl = b.RefName
		}
		labels = append(labels, lbl)
		refByLabel[lbl] = b.RefName
		labelByRef[b.RefName] = lbl
	}
	return labels, refByLabel, labelByRef
}

func (a *App) populateCommitContextMenu(m *ui.Menu, commit gitgraph.Commit, includeExpand bool) {
	tr := i18n.T().GitGraph
	if !commit.IsUncommitted {
		if m.Item(tr.CopyHash).Chosen() {
			a.CopyGitText(commit.Hash)
		}
		if m.Item(tr.CopyShortHash).Chosen() {
			a.CopyGitText(commit.ShortHash)
		}
		if m.Item(tr.CopySubject).Chosen() {
			a.CopyGitText(commit.Subject)
		}
		if a.Git.Detail != nil && a.Git.DetailHash == commit.Hash && a.Git.Detail.Body != "" {
			if m.Item(tr.CopyMessage).Chosen() {
				a.CopyGitText(strings.TrimSpace(a.Git.Detail.Subject + "\n\n" + a.Git.Detail.Body))
			}
		}
	}
	if includeExpand {
		if !commit.IsUncommitted {
			m.Separator()
		}
		if m.Item(tr.ExpandView).Chosen() {
			a.SelectGitCommit(commit.Hash)
			a.ActionExpandGitGraph()
		}
	}
}
