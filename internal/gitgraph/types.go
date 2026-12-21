// Package gitgraph provides a read-only Git repository inspector and commit
// swimlane graph layout engine with zero UI or CGO dependencies.
package gitgraph

import "time"

// UncommittedHash is the synthetic identifier used for the working-tree
// uncommitted changes row pinned above HEAD.
const UncommittedHash = "*"

// LaneColorCount is the number of distinct lane colors cycled by the graph
// layout engine so adjacent parallel branches remain visually distinct.
const LaneColorCount = 8

// RefKind classifies a Git decoration badge attached to a commit.
type RefKind uint8

const (
	RefHead RefKind = iota
	RefLocalBranch
	RefRemoteBranch
	RefTag
	RefStash
)

// Ref describes a branch, tag, stash, or detached HEAD marker on a commit.
type Ref struct {
	Name     string
	FullName string
	Kind     RefKind
	IsHead   bool
	Remote   string
}

// Commit represents one row in the commit graph, either a real Git commit or
// the synthetic uncommitted-changes row (IsUncommitted == true).
type Commit struct {
	Hash             string
	ShortHash        string
	Parents          []string
	AuthorName       string
	AuthorEmail      string
	AuthorDate       time.Time
	CommitterName    string
	CommitterEmail   string
	CommitterDate    time.Time
	Subject          string
	Refs             []Ref
	IsUncommitted    bool
	IsHead           bool
	IsMerge          bool
	UncommittedCount int
}

// BranchOption represents a selectable branch in the repository filter menu.
type BranchOption struct {
	Name     string
	RefName  string
	IsRemote bool
	IsHead   bool
}

// FileChange summarizes a single path touched by a commit or the working tree.
type FileChange struct {
	Path           string
	OldPath        string
	Status         string // Single-letter git status: A, M, D, R, C, U, or ? for untracked.
	StagedStatus   string // Index status letter from porcelain X column (empty when unstaged).
	UnstagedStatus string // Worktree status letter from porcelain Y column (empty when clean).
	Additions      int
	Deletions      int
	Binary         bool
	Staged         bool
	Unstaged       bool
}

// CommitDetail holds full commit metadata and changed-file statistics loaded
// on demand when the user selects a commit row.
type CommitDetail struct {
	Hash           string
	ShortHash      string
	Parents        []string
	AuthorName     string
	AuthorEmail    string
	AuthorDate     time.Time
	CommitterName  string
	CommitterEmail string
	CommitterDate  time.Time
	Subject        string
	Body           string
	Files          []FileChange
	TotalAdditions int
	TotalDeletions int
	IsUncommitted  bool
}

// DiffLineKind categorizes one line of a unified diff for syntax tinting.
type DiffLineKind uint8

const (
	DiffMeta DiffLineKind = iota
	DiffHunk
	DiffContext
	DiffAdd
	DiffDel
)

// DiffLine holds a single line of a parsed unified diff with optional 1-based
// old/new file line numbers (0 when not applicable to the line kind).
type DiffLine struct {
	Kind   DiffLineKind
	OldNum int
	NewNum int
	Text   string
}

// FileDiff holds the parsed unified diff for one changed file.
type FileDiff struct {
	Path      string
	OldPath   string
	Binary    bool
	Lines     []DiffLine
	Truncated bool
}

// LoadOptions configures how a repository snapshot is queried.
type LoadOptions struct {
	Branch         string // Empty queries all branches (respecting IncludeRemotes).
	IncludeRemotes bool
	Limit          int // Max real commits returned; defaults to 250 when <= 0.
}

// Snapshot is an immutable point-in-time read-only view of a Git repository's
// commit history, branch list, working-tree changes, and precomputed graph.
type Snapshot struct {
	RepoRoot         string
	RepoName         string
	HeadBranch       string
	HeadHash         string
	DetachedHead     bool
	Branches         []BranchOption
	Commits          []Commit
	Graph            GraphLayout
	HasMore          bool
	UncommittedFiles []FileChange
	LoadedAt         time.Time
}

// LaneSegment describes a single vector path inside one commit row.
// Coordinates are logical lane column indices (0-based from left).
type LaneSegment struct {
	FromCol int
	ToCol   int
	Color   int // Index in [0, LaneColorCount).
	Dashed  bool
}

// RowLayout stores every line segment and node marker needed to paint one row
// of the commit graph independently inside a virtualized list.
type RowLayout struct {
	NodeCol        int
	NodeColor      int
	IsHead         bool
	IsMerge        bool
	IsUncommitted  bool
	PassThrough    []LaneSegment // Full-height vertical rails passing behind this row.
	TopSegments    []LaneSegment // Top-edge to row-center segments converging on NodeCol.
	BottomSegments []LaneSegment // Row-center to bottom-edge segments leaving NodeCol.
	MaxCol         int
}

// GraphLayout holds per-row lane geometry aligned 1:1 with a commit slice.
type GraphLayout struct {
	Rows    []RowLayout
	MaxCols int
}
