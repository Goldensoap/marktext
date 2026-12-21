package gitgraph

import "strings"

type laneSlot struct {
	targetHash string
	color      int
	dashed     bool
}

// ComputeLayout assigns stable swimlane columns and colors to commits in
// display order. Every cross-row segment enters and leaves row boundaries
// vertically at its column center so virtualized rows connect seamlessly.
func ComputeLayout(commits []Commit) GraphLayout {
	if len(commits) == 0 {
		return GraphLayout{}
	}

	rows := make([]RowLayout, len(commits))
	var lanes []laneSlot
	nextColor := 0
	overallMaxCol := 0

	for i, commit := range commits {
		var matches []int
		for col, slot := range lanes {
			if slot.targetHash == commit.Hash {
				matches = append(matches, col)
			}
		}

		var nodeCol int
		var nodeColor int
		var row RowLayout
		row.IsHead = commit.IsHead
		row.IsMerge = commit.IsMerge
		row.IsUncommitted = commit.IsUncommitted

		if len(matches) > 0 {
			nodeCol = matches[0]
			nodeColor = lanes[nodeCol].color
		} else {
			nodeCol = findFreeSlot(lanes)
			if nodeCol == len(lanes) {
				lanes = append(lanes, laneSlot{})
			}
			nodeColor = pickLaneColor(lanes, nodeCol, &nextColor)
		}
		row.NodeCol = nodeCol
		row.NodeColor = nodeColor

		// Classify all active lanes arriving from the row above before mutating
		// lane assignments for this commit's parents.
		for col, slot := range lanes {
			if slot.targetHash == "" {
				continue
			}
			if col == nodeCol {
				row.TopSegments = append(row.TopSegments, LaneSegment{
					FromCol: col,
					ToCol:   nodeCol,
					Color:   slot.color,
					Dashed:  slot.dashed,
				})
				continue
			}
			if slot.targetHash == commit.Hash {
				row.TopSegments = append(row.TopSegments, LaneSegment{
					FromCol: col,
					ToCol:   nodeCol,
					Color:   slot.color,
					Dashed:  slot.dashed,
				})
				continue
			}
			row.PassThrough = append(row.PassThrough, LaneSegment{
				FromCol: col,
				ToCol:   col,
				Color:   slot.color,
				Dashed:  slot.dashed,
			})
		}

		// Release every incoming slot that terminated at this commit.
		for _, col := range matches {
			lanes[col] = laneSlot{}
		}

		rowMaxCol := max(nodeCol, len(lanes)-1)

		// Route outgoing parent edges from the commit center to the bottom edge.
		for pIdx, parentHash := range commit.Parents {
			if parentHash == "" {
				continue
			}
			existingCol := findTargetSlot(lanes, parentHash)
			if pIdx == 0 {
				if existingCol >= 0 {
					segColor := nodeColor
					if commit.IsUncommitted {
						segColor = lanes[existingCol].color
					}
					row.BottomSegments = append(row.BottomSegments, LaneSegment{
						FromCol: nodeCol,
						ToCol:   existingCol,
						Color:   segColor,
						Dashed:  commit.IsUncommitted,
					})
					rowMaxCol = max(rowMaxCol, existingCol)
				} else {
					lanes[nodeCol] = laneSlot{
						targetHash: parentHash,
						color:      nodeColor,
						dashed:     commit.IsUncommitted,
					}
					row.BottomSegments = append(row.BottomSegments, LaneSegment{
						FromCol: nodeCol,
						ToCol:   nodeCol,
						Color:   nodeColor,
						Dashed:  commit.IsUncommitted,
					})
				}
				continue
			}

			if existingCol >= 0 {
				row.BottomSegments = append(row.BottomSegments, LaneSegment{
					FromCol: nodeCol,
					ToCol:   existingCol,
					Color:   lanes[existingCol].color,
				})
				rowMaxCol = max(rowMaxCol, existingCol)
			} else {
				newCol := findFreeSlot(lanes)
				if newCol == len(lanes) {
					lanes = append(lanes, laneSlot{})
				}
				newColor := pickLaneColor(lanes, newCol, &nextColor)
				lanes[newCol] = laneSlot{
					targetHash: parentHash,
					color:      newColor,
				}
				row.BottomSegments = append(row.BottomSegments, LaneSegment{
					FromCol: nodeCol,
					ToCol:   newCol,
					Color:   newColor,
				})
				rowMaxCol = max(rowMaxCol, newCol)
			}
		}

		// Trim empty trailing columns so the graph stays compact horizontally.
		for len(lanes) > 0 && lanes[len(lanes)-1].targetHash == "" {
			lanes = lanes[:len(lanes)-1]
		}

		row.MaxCol = rowMaxCol
		if rowMaxCol > overallMaxCol {
			overallMaxCol = rowMaxCol
		}
		rows[i] = row
	}

	return GraphLayout{
		Rows:    rows,
		MaxCols: overallMaxCol + 1,
	}
}

// FilterCommits returns the subset of commits matching query case-insensitively
// against commit subject, hash, author name/email, or attached ref names.
func FilterCommits(commits []Commit, query string) []Commit {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return commits
	}
	needle := strings.ToLower(trimmed)
	out := make([]Commit, 0, len(commits))
	for _, commit := range commits {
		if commitMatchesQuery(commit, needle) {
			out = append(out, commit)
		}
	}
	return out
}

func commitMatchesQuery(c Commit, needle string) bool {
	if strings.Contains(strings.ToLower(c.Subject), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(c.Hash), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(c.ShortHash), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(c.AuthorName), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(c.AuthorEmail), needle) {
		return true
	}
	for _, ref := range c.Refs {
		if strings.Contains(strings.ToLower(ref.Name), needle) {
			return true
		}
	}
	return false
}

func findFreeSlot(lanes []laneSlot) int {
	for i, slot := range lanes {
		if slot.targetHash == "" {
			return i
		}
	}
	return len(lanes)
}

func findTargetSlot(lanes []laneSlot, targetHash string) int {
	for i, slot := range lanes {
		if slot.targetHash == targetHash {
			return i
		}
	}
	return -1
}

func pickLaneColor(lanes []laneSlot, col int, nextColor *int) int {
	for range LaneColorCount {
		candidate := (*nextColor) % LaneColorCount
		*nextColor = (*nextColor + 1) % LaneColorCount
		if !adjacentUsesColor(lanes, col, candidate) {
			return candidate
		}
	}
	candidate := (*nextColor) % LaneColorCount
	*nextColor = (*nextColor + 1) % LaneColorCount
	return candidate
}

func adjacentUsesColor(lanes []laneSlot, col int, color int) bool {
	if col > 0 && lanes[col-1].targetHash != "" && lanes[col-1].color == color {
		return true
	}
	if col+1 < len(lanes) && lanes[col+1].targetHash != "" && lanes[col+1].color == color {
		return true
	}
	return false
}
