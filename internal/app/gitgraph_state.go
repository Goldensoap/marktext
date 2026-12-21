package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/gitgraph"
	"github.com/marktext/marktext/internal/i18n"
)

type gitRepoStatus uint8

const (
	gitStatusNoFolder gitRepoStatus = iota
	gitStatusIdle
	gitStatusLoading
	gitStatusNotRepo
	gitStatusNoGit
	gitStatusReady
	gitStatusError
)

type gitDiffScope uint8

const (
	gitDiffScopeCombined gitDiffScope = iota
	gitDiffScopeStaged
	gitDiffScopeUnstaged
)

const (
	gitGraphInitialLimit = 250
	gitGraphPageStep     = 250
	gitCommandTimeout    = 15 * time.Second
)

// GitGraphState holds the read-only Source Control & Git Graph state, async
// generation guards, and UI scroll/split state shared between the sidebar
// working-tree changes panel and the main workspace Git Graph view.
type GitGraphState struct {
	Expanded          bool
	autoExpandPending bool

	FolderPath string
	RepoRoot   string
	Status     gitRepoStatus
	ErrorMsg   string

	Snapshot       *gitgraph.Snapshot
	BranchFilter   string // Empty displays all branches; otherwise a full git ref name.
	IncludeRemotes bool
	SearchQuery    string
	Limit          int

	StagedCollapsed   bool
	UnstagedCollapsed bool

	SelectedHash  string
	Detail        *gitgraph.CommitDetail
	DetailHash    string
	DetailLoading bool
	DetailError   string

	SelectedFile      string
	SelectedDiffScope gitDiffScope
	Diff              *gitgraph.FileDiff
	DiffKey           string
	DiffLoading       bool
	DiffError         string
	DiffWrap          bool

	// Cached filter projection invalidated whenever Snapshot or SearchQuery changes.
	filteredSnap    *gitgraph.Snapshot
	filteredQuery   string
	filteredCommits []gitgraph.Commit
	filteredGraph   gitgraph.GraphLayout

	// Generation counters discard stale results from superseded background queries.
	loadGen   uint64
	detailGen uint64
	diffGen   uint64

	// LastCopied records the latest clipboard payload so headless tests can assert copies.
	LastCopied string

	MainList         ui.ListState
	DiffList         ui.ListState
	MainSplitPercent float32 // Percentage height of commit table when detail pane is open.
	DetailFilesWidth float32 // Logical pixels for metadata+files pane in detail view.
}

func newGitGraphState() GitGraphState {
	return GitGraphState{
		Status:           gitStatusNoFolder,
		IncludeRemotes:   true,
		Limit:            gitGraphInitialLimit,
		DiffWrap:         true,
		MainSplitPercent: 56,
		DetailFilesWidth: 290,
	}
}

// OnWorkspaceFolderChanged resets Git state when the active workspace folder
// changes, eagerly loading when the Source Control sidebar or Git Graph is open.
func (a *App) OnWorkspaceFolderChanged(folderPath string) {
	cleaned := strings.TrimSpace(folderPath)
	if cleaned == "" {
		a.resetGitGraph(gitStatusNoFolder, "")
		return
	}
	if a.Git.FolderPath == cleaned && a.Git.Status == gitStatusReady {
		return
	}
	wasExpanded := a.Git.Expanded
	a.resetGitGraph(gitStatusIdle, cleaned)
	if a.Prefs.SidebarTab == config.SidebarGit || wasExpanded {
		a.Git.autoExpandPending = true
		a.RefreshGitGraph()
	}
}

func (a *App) resetGitGraph(status gitRepoStatus, folderPath string) {
	a.Git.loadGen++
	a.Git.detailGen++
	a.Git.diffGen++

	a.Git.Expanded = false
	a.Git.autoExpandPending = false
	a.Git.FolderPath = folderPath
	a.Git.RepoRoot = ""
	a.Git.Status = status
	a.Git.ErrorMsg = ""
	a.Git.Snapshot = nil
	a.Git.BranchFilter = ""
	a.Git.SearchQuery = ""
	a.Git.Limit = gitGraphInitialLimit
	a.Git.SelectedHash = ""
	a.Git.Detail = nil
	a.Git.DetailHash = ""
	a.Git.DetailLoading = false
	a.Git.DetailError = ""
	a.Git.SelectedFile = ""
	a.Git.SelectedDiffScope = gitDiffScopeCombined
	a.Git.Diff = nil
	a.Git.DiffKey = ""
	a.Git.DiffLoading = false
	a.Git.DiffError = ""
	a.Git.filteredSnap = nil
	a.Git.filteredQuery = ""
	a.Git.filteredCommits = nil
	a.Git.filteredGraph = gitgraph.GraphLayout{}
	a.Git.MainList = ui.ListState{}
	a.Git.DiffList = ui.ListState{}
}

// EnsureGitGraphLoaded triggers an initial repository scan whenever the user
// enters the Source Control sidebar or Git Graph view for an uninspected folder.
func (a *App) EnsureGitGraphLoaded() {
	if a.FolderPath == "" {
		a.Git.Status = gitStatusNoFolder
		a.Git.autoExpandPending = false
		return
	}
	if a.Git.FolderPath != a.FolderPath {
		a.resetGitGraph(gitStatusIdle, a.FolderPath)
	}
	if a.Git.Status == gitStatusIdle {
		a.RefreshGitGraph()
	}
}

// RefreshGitGraph reloads the commit graph, branches, and working-tree status
// for the currently opened workspace folder.
func (a *App) RefreshGitGraph() {
	if a.FolderPath == "" {
		a.resetGitGraph(gitStatusNoFolder, "")
		return
	}

	dir := a.FolderPath
	a.Git.FolderPath = dir
	if a.Git.Limit <= 0 {
		a.Git.Limit = gitGraphInitialLimit
	}
	opts := gitgraph.LoadOptions{
		Branch:         a.Git.BranchFilter,
		IncludeRemotes: a.Git.IncludeRemotes,
		Limit:          a.Git.Limit,
	}

	a.Git.loadGen++
	gen := a.Git.loadGen
	a.Git.Status = gitStatusLoading
	a.Git.ErrorMsg = ""

	a.runGitTask(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
		defer cancel()
		snap, err := gitgraph.LoadSnapshot(ctx, dir, opts)
		return func() {
			if a.Git.loadGen != gen {
				return
			}
			a.applyGitSnapshot(snap, err)
		}
	})
}

func (a *App) applyGitSnapshot(snap *gitgraph.Snapshot, err error) {
	if err != nil {
		a.Git.autoExpandPending = false
		a.Git.Snapshot = nil
		a.Git.RepoRoot = ""
		a.Git.filteredSnap = nil
		a.Git.filteredCommits = nil
		a.Git.filteredGraph = gitgraph.GraphLayout{}
		switch {
		case errors.Is(err, gitgraph.ErrGitNotFound):
			a.Git.Status = gitStatusNoGit
		case errors.Is(err, gitgraph.ErrNotRepository):
			a.Git.Status = gitStatusNotRepo
		default:
			a.Git.Status = gitStatusError
			a.Git.ErrorMsg = err.Error()
		}
		return
	}

	a.Git.Status = gitStatusReady
	a.Git.RepoRoot = snap.RepoRoot
	a.Git.Snapshot = snap
	a.Git.ErrorMsg = ""
	a.Git.filteredSnap = nil

	if a.Git.autoExpandPending {
		a.Git.autoExpandPending = false
		a.Git.Expanded = true
		a.RefreshWindowChrome()
	}

	if a.Git.SelectedHash != "" && containsCommitHash(snap.Commits, a.Git.SelectedHash) {
		a.loadGitCommitDetail(a.Git.SelectedHash, a.Git.SelectedFile, a.Git.SelectedDiffScope)
		return
	}
	a.Git.SelectedHash = ""
	a.Git.Detail = nil
	a.Git.DetailHash = ""
	a.Git.SelectedFile = ""
	a.Git.SelectedDiffScope = gitDiffScopeCombined
	a.Git.Diff = nil
	a.Git.DiffKey = ""
}

// LoadMoreGitCommits increases the commit window and refreshes the graph.
func (a *App) LoadMoreGitCommits() {
	if a.Git.Status != gitStatusReady || a.Git.Snapshot == nil || !a.Git.Snapshot.HasMore {
		return
	}
	a.Git.Limit += gitGraphPageStep
	a.RefreshGitGraph()
}

// ActionShowGitGraphSidebar activates the Source Control sidebar panel and
// automatically opens the main workspace Git Graph whenever a Git repository is
// loaded, matching VS Code's Source Control + Git Graph layout.
func (a *App) ActionShowGitGraphSidebar() {
	a.Prefs.ShowSidebar = true
	a.Prefs.SidebarTab = config.SidebarGit
	a.SavePreferences()

	if a.FolderPath == "" {
		a.Git.Status = gitStatusNoFolder
		a.Git.autoExpandPending = false
		return
	}
	if a.Git.FolderPath != a.FolderPath {
		a.resetGitGraph(gitStatusIdle, a.FolderPath)
	}
	if a.Git.Status == gitStatusReady {
		a.Git.Expanded = true
		a.RefreshWindowChrome()
		return
	}
	a.Git.autoExpandPending = true
	if a.Git.Status == gitStatusIdle {
		a.RefreshGitGraph()
	}
}

// ActionExpandGitGraph opens the full-width read-only Git Graph view inside the
// main workspace area.
func (a *App) ActionExpandGitGraph() {
	a.Prefs.ShowSidebar = true
	a.Prefs.SidebarTab = config.SidebarGit
	a.Git.Expanded = true
	a.Git.autoExpandPending = false
	a.EnsureGitGraphLoaded()
	a.RefreshWindowChrome()
}

// ActionCloseExpandedGitGraph returns the main workspace area to the Markdown editor.
func (a *App) ActionCloseExpandedGitGraph() {
	a.Git.autoExpandPending = false
	if !a.Git.Expanded {
		return
	}
	a.Git.Expanded = false
	a.RefreshWindowChrome()
}

// InspectWorkingTreeFile selects the uncommitted-changes node in the main Git
// Graph and loads the staged or unstaged unified diff for file.
func (a *App) InspectWorkingTreeFile(file gitgraph.FileChange, staged bool) {
	a.Git.Expanded = true
	a.Git.autoExpandPending = false
	scope := gitDiffScopeUnstaged
	scopedFile := file
	if staged {
		scope = gitDiffScopeStaged
		scopedFile.Staged = true
		scopedFile.Unstaged = false
		if scopedFile.StagedStatus != "" {
			scopedFile.Status = scopedFile.StagedStatus
		}
	} else {
		scopedFile.Staged = false
		scopedFile.Unstaged = true
		if scopedFile.UnstagedStatus != "" {
			scopedFile.Status = scopedFile.UnstagedStatus
		}
	}

	a.Git.SelectedHash = gitgraph.UncommittedHash
	a.Git.SelectedFile = scopedFile.Path
	a.Git.SelectedDiffScope = scope
	a.RefreshWindowChrome()

	if a.Git.DetailHash == gitgraph.UncommittedHash && a.Git.Detail != nil {
		a.SelectGitFileWithScope(scopedFile, scope)
		return
	}
	a.loadGitCommitDetail(gitgraph.UncommittedHash, scopedFile.Path, scope)
}

// SelectGitCommit highlights hash in the main Git Graph and loads its full
// metadata and changed-file list.
func (a *App) SelectGitCommit(hash string) {
	if hash == "" {
		a.ClearGitSelection()
		return
	}
	if a.Git.SelectedHash == hash && a.Git.DetailHash == hash && a.Git.Detail != nil {
		return
	}
	a.Git.SelectedHash = hash
	a.Git.SelectedFile = ""
	a.Git.SelectedDiffScope = gitDiffScopeCombined
	a.Git.Diff = nil
	a.Git.DiffKey = ""
	a.Git.DiffError = ""
	a.loadGitCommitDetail(hash, "", gitDiffScopeCombined)
}

// ClearGitSelection collapses the bottom commit detail & diff panel.
func (a *App) ClearGitSelection() {
	a.Git.detailGen++
	a.Git.diffGen++
	a.Git.SelectedHash = ""
	a.Git.Detail = nil
	a.Git.DetailHash = ""
	a.Git.DetailLoading = false
	a.Git.DetailError = ""
	a.Git.SelectedFile = ""
	a.Git.SelectedDiffScope = gitDiffScopeCombined
	a.Git.Diff = nil
	a.Git.DiffKey = ""
	a.Git.DiffLoading = false
	a.Git.DiffError = ""
}

// JumpToGitCommit selects targetHash and scrolls the main graph list to it.
func (a *App) JumpToGitCommit(targetHash string) {
	commits, _ := a.visibleGitCommits()
	idx := indexOfCommitHash(commits, targetHash)
	if idx < 0 {
		return
	}
	a.SelectGitCommit(targetHash)
	a.Git.MainList.ScrollIntoView(idx)
}

func (a *App) loadGitCommitDetail(hash string, preferredFile string, scope gitDiffScope) {
	if a.Git.RepoRoot == "" || hash == "" {
		return
	}
	repoRoot := a.Git.RepoRoot
	a.Git.detailGen++
	gen := a.Git.detailGen
	a.Git.DetailLoading = true
	a.Git.DetailError = ""

	a.runGitTask(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
		defer cancel()
		detail, err := gitgraph.LoadCommitDetail(ctx, repoRoot, hash)
		return func() {
			if a.Git.detailGen != gen {
				return
			}
			a.Git.DetailLoading = false
			if err != nil {
				a.Git.Detail = nil
				a.Git.DetailHash = ""
				a.Git.DetailError = err.Error()
				return
			}
			a.Git.Detail = detail
			a.Git.DetailHash = hash
			a.Git.DetailError = ""

			if len(detail.Files) == 0 {
				a.Git.SelectedFile = ""
				a.Git.Diff = nil
				a.Git.DiffKey = ""
				return
			}
			if preferredFile != "" {
				for _, f := range detail.Files {
					if f.Path == preferredFile {
						a.SelectGitFileWithScope(applyScopeToFile(f, scope), scope)
						return
					}
				}
			}
			a.SelectGitFileWithScope(detail.Files[0], gitDiffScopeCombined)
		}
	})
}

func applyScopeToFile(file gitgraph.FileChange, scope gitDiffScope) gitgraph.FileChange {
	switch scope {
	case gitDiffScopeStaged:
		file.Staged = true
		file.Unstaged = false
		if file.StagedStatus != "" {
			file.Status = file.StagedStatus
		}
	case gitDiffScopeUnstaged:
		file.Staged = false
		file.Unstaged = true
		if file.UnstagedStatus != "" {
			file.Status = file.UnstagedStatus
		}
	}
	return file
}

// SelectGitFile loads the unified diff for file within the currently selected commit.
func (a *App) SelectGitFile(file gitgraph.FileChange) {
	a.SelectGitFileWithScope(file, gitDiffScopeCombined)
}

// SelectGitFileWithScope loads a combined, staged-only, or unstaged-only diff
// for file within the active commit or working tree.
func (a *App) SelectGitFileWithScope(file gitgraph.FileChange, scope gitDiffScope) {
	if a.Git.RepoRoot == "" || a.Git.SelectedHash == "" {
		return
	}
	diffKey := fmt.Sprintf("%s\x00%d\x00%s", a.Git.SelectedHash, scope, file.Path)
	if a.Git.DiffKey == diffKey && a.Git.Diff != nil {
		a.Git.SelectedFile = file.Path
		a.Git.SelectedDiffScope = scope
		return
	}
	a.Git.SelectedFile = file.Path
	a.Git.SelectedDiffScope = scope
	a.Git.diffGen++
	gen := a.Git.diffGen
	a.Git.DiffLoading = true
	a.Git.DiffError = ""
	a.Git.Diff = nil
	a.Git.DiffList = ui.ListState{}

	repoRoot := a.Git.RepoRoot
	commitHash := a.Git.SelectedHash
	targetFile := applyScopeToFile(file, scope)

	a.runGitTask(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
		defer cancel()
		diff, err := gitgraph.LoadFileDiff(ctx, repoRoot, commitHash, targetFile)
		return func() {
			if a.Git.diffGen != gen {
				return
			}
			a.Git.DiffLoading = false
			if err != nil {
				a.Git.Diff = nil
				a.Git.DiffKey = ""
				a.Git.DiffError = err.Error()
				return
			}
			a.Git.Diff = diff
			a.Git.DiffKey = diffKey
			a.Git.DiffError = ""
		}
	})
}

// OpenGitFileInEditor opens a changed repository file in MarkText and returns
// the main workspace to the editor.
func (a *App) OpenGitFileInEditor(relPath string) {
	if a.Git.RepoRoot == "" || relPath == "" {
		return
	}
	fullPath := filepath.Join(a.Git.RepoRoot, filepath.FromSlash(relPath))
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		a.enqueueToast(fmt.Sprintf(i18n.T().Dialog.OpenError, relPath))
		return
	}
	_, openErr := a.OpenFilePath(fullPath)
	if openErr == nil {
		a.Git.Expanded = false
		a.Git.autoExpandPending = false
		a.RefreshWindowChrome()
	}
}

// CopyGitText copies text to the system clipboard (skipped when headless) and
// displays a localized confirmation toast.
func (a *App) CopyGitText(text string) {
	if text == "" {
		return
	}
	a.Git.LastCopied = text
	if a.Win != nil {
		mygo.Clipboard.WriteText(text)
	}
	a.enqueueToast(i18n.T().GitGraph.CopiedToast)
}

func (a *App) visibleGitCommits() ([]gitgraph.Commit, gitgraph.GraphLayout) {
	snap := a.Git.Snapshot
	if snap == nil {
		return nil, gitgraph.GraphLayout{}
	}
	q := strings.TrimSpace(a.Git.SearchQuery)
	if q == "" {
		return snap.Commits, snap.Graph
	}
	if a.Git.filteredSnap == snap && a.Git.filteredQuery == q {
		return a.Git.filteredCommits, a.Git.filteredGraph
	}
	filtered := gitgraph.FilterCommits(snap.Commits, q)
	layout := gitgraph.ComputeLayout(filtered)
	a.Git.filteredSnap = snap
	a.Git.filteredQuery = q
	a.Git.filteredCommits = filtered
	a.Git.filteredGraph = layout
	return filtered, layout
}

// runGitTask executes work on a background goroutine when attached to a live
// window so git I/O never stalls GPU frames, or runs synchronously in headless
// unit tests (Win == nil) for deterministic assertions.
func (a *App) runGitTask(work func() func()) {
	if a.Win == nil {
		apply := work()
		if apply != nil {
			apply()
		}
		return
	}
	go func() {
		apply := work()
		if apply != nil {
			a.updateUI(apply)
		}
	}()
}

func containsCommitHash(commits []gitgraph.Commit, hash string) bool {
	return indexOfCommitHash(commits, hash) >= 0
}

func indexOfCommitHash(commits []gitgraph.Commit, hash string) int {
	for i, c := range commits {
		if c.Hash == hash {
			return i
		}
	}
	return -1
}

func formatCommitTableDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006-01-02 15:04")
}

func formatCommitFullDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006-01-02 15:04:05")
}
