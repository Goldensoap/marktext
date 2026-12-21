package gitgraph

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeLayout_BranchAndMergeContinuity(t *testing.T) {
	// History (newest first):
	//   *   m1 (HEAD, merge of c2 and f1)
	//   |\
	//   | * f1 (parent c1)
	//   * | c2 (parent c1)
	//   |/
	//   * c1 (root)
	commits := []Commit{
		{Hash: "m1", ShortHash: "m1", Parents: []string{"c2", "f1"}, IsHead: true, IsMerge: true},
		{Hash: "f1", ShortHash: "f1", Parents: []string{"c1"}},
		{Hash: "c2", ShortHash: "c2", Parents: []string{"c1"}},
		{Hash: "c1", ShortHash: "c1"},
	}

	layout := ComputeLayout(commits)
	if len(layout.Rows) != 4 {
		t.Fatalf("expected 4 layout rows, got %d", len(layout.Rows))
	}
	if layout.MaxCols != 2 {
		t.Fatalf("expected max 2 columns for single branch/merge, got %d", layout.MaxCols)
	}

	// Merge commit m1 starts on col 0 and forks col 0 -> 0 (c2) and col 0 -> 1 (f1).
	if layout.Rows[0].NodeCol != 0 || !layout.Rows[0].IsMerge || !layout.Rows[0].IsHead {
		t.Fatalf("unexpected row 0 layout: %+v", layout.Rows[0])
	}
	if len(layout.Rows[0].BottomSegments) != 2 {
		t.Fatalf("expected 2 bottom segments on merge row, got %d", len(layout.Rows[0].BottomSegments))
	}

	// f1 sits on col 1 while c2's lane passes through on col 0.
	if layout.Rows[1].NodeCol != 1 {
		t.Fatalf("expected f1 on col 1, got col %d", layout.Rows[1].NodeCol)
	}
	if len(layout.Rows[1].PassThrough) != 1 || layout.Rows[1].PassThrough[0].FromCol != 0 {
		t.Fatalf("expected col 0 pass-through on row 1, got %+v", layout.Rows[1].PassThrough)
	}

	// c2 on col 0 connects to c1 already targeted by col 1, collapsing back cleanly.
	if layout.Rows[2].NodeCol != 0 {
		t.Fatalf("expected c2 on col 0, got col %d", layout.Rows[2].NodeCol)
	}

	// Root commit c1 has no bottom segments.
	if len(layout.Rows[3].BottomSegments) != 0 {
		t.Fatalf("expected no bottom segments on root commit, got %+v", layout.Rows[3].BottomSegments)
	}
}

func TestComputeLayout_UncommittedDashedLine(t *testing.T) {
	commits := []Commit{
		{Hash: UncommittedHash, ShortHash: "*", Parents: []string{"h1"}, IsUncommitted: true},
		{Hash: "h1", ShortHash: "h1", IsHead: true},
	}

	layout := ComputeLayout(commits)
	if len(layout.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(layout.Rows))
	}
	if len(layout.Rows[0].BottomSegments) != 1 || !layout.Rows[0].BottomSegments[0].Dashed {
		t.Fatalf("expected dashed outgoing segment from uncommitted row, got %+v", layout.Rows[0].BottomSegments)
	}
	if len(layout.Rows[1].TopSegments) != 1 || !layout.Rows[1].TopSegments[0].Dashed {
		t.Fatalf("expected dashed incoming segment into HEAD row, got %+v", layout.Rows[1].TopSegments)
	}
}

func TestParseDecorations_OrdersHeadLocalRemoteAndTags(t *testing.T) {
	refs, isHead := parseDecorations("tag: refs/tags/v1.0.0, refs/remotes/origin/main, refs/remotes/origin/HEAD, HEAD -> refs/heads/main, refs/heads/dev")
	if !isHead {
		t.Fatalf("expected isHead true")
	}
	if len(refs) != 4 {
		t.Fatalf("expected 4 refs (excluding origin/HEAD), got %d: %+v", len(refs), refs)
	}
	if refs[0].Name != "main" || !refs[0].IsHead || refs[0].Kind != RefLocalBranch {
		t.Fatalf("expected HEAD local branch first, got %+v", refs[0])
	}
	if refs[1].Name != "dev" || refs[1].Kind != RefLocalBranch {
		t.Fatalf("expected local branch second, got %+v", refs[1])
	}
	if refs[2].Name != "origin/main" || refs[2].Kind != RefRemoteBranch {
		t.Fatalf("expected remote branch third, got %+v", refs[2])
	}
	if refs[3].Name != "v1.0.0" || refs[3].Kind != RefTag {
		t.Fatalf("expected tag fourth, got %+v", refs[3])
	}
}

func TestParseUnifiedDiff_LineNumbersAndKinds(t *testing.T) {
	raw := strings.Join([]string{
		"diff --git a/notes.md b/notes.md",
		"index 1111111..2222222 100644",
		"--- a/notes.md",
		"+++ b/notes.md",
		"@@ -2,3 +2,4 @@ heading",
		" unchanged",
		"-old line",
		"+new line 1",
		"+new line 2",
		" tail",
	}, "\n")

	lines, binary, truncated := ParseUnifiedDiff(raw, 100)
	if binary || truncated {
		t.Fatalf("unexpected binary=%v truncated=%v", binary, truncated)
	}

	var adds, dels, hunks int
	for _, l := range lines {
		switch l.Kind {
		case DiffHunk:
			hunks++
		case DiffAdd:
			adds++
		case DiffDel:
			dels++
		}
	}
	if hunks != 1 || adds != 2 || dels != 1 {
		t.Fatalf("expected 1 hunk, 2 adds, 1 del; got hunks=%d adds=%d dels=%d", hunks, adds, dels)
	}

	// Verify line numbering on the first added line (old line 3 removed, new lines 3 and 4 added).
	foundAdd := false
	for _, l := range lines {
		if l.Kind == DiffAdd && l.Text == "new line 1" {
			foundAdd = true
			if l.NewNum != 3 || l.OldNum != 0 {
				t.Fatalf("expected NewNum=3 OldNum=0 for first added line, got old=%d new=%d", l.OldNum, l.NewNum)
			}
		}
	}
	if !foundAdd {
		t.Fatalf("missing expected added line in parsed diff")
	}
}

func TestLoadSnapshotAndDetails_RealGitRepo(t *testing.T) {
	_, lookErr := exec.LookPath("git")
	if lookErr != nil {
		t.Skip("git executable not available in test environment")
	}

	repo := t.TempDir()
	mustGit(t, repo, "init", "-b", "main")
	mustGit(t, repo, "config", "user.name", "Tester")
	mustGit(t, repo, "config", "user.email", "tester@example.com")

	// Initial commit with Chinese filename to verify core.quotepath=false.
	mustWriteFile(t, filepath.Join(repo, "说明.md"), "# 初始文档\n\n第一行\n")
	mustGit(t, repo, "add", ".")
	mustGit(t, repo, "commit", "-m", "初始提交")

	// Branch + commit + merge back to main.
	mustGit(t, repo, "checkout", "-b", "feature/graph")
	mustWriteFile(t, filepath.Join(repo, "graph.md"), "# Git 图谱\n")
	mustGit(t, repo, "add", ".")
	mustGit(t, repo, "commit", "-m", "新增图谱说明")

	mustGit(t, repo, "checkout", "main")
	mustWriteFile(t, filepath.Join(repo, "说明.md"), "# 初始文档\n\n第一行\n主分支更新\n")
	mustGit(t, repo, "add", ".")
	mustGit(t, repo, "commit", "-m", "主分支更新说明")
	mustGit(t, repo, "merge", "--no-ff", "feature/graph", "-m", "合并图谱分支")
	mustGit(t, repo, "tag", "v0.1.0")

	// Create one modified file and one untracked file to test uncommitted row + diff.
	mustWriteFile(t, filepath.Join(repo, "说明.md"), "# 初始文档\n\n第一行\n主分支更新\n未提交修改\n")
	mustWriteFile(t, filepath.Join(repo, "草稿.md"), "# 新草稿\n")

	ctx := context.Background()
	subDir := filepath.Join(repo, "sub")
	mkdirErr := os.MkdirAll(subDir, 0o755)
	if mkdirErr != nil {
		t.Fatalf("mkdir subdir: %v", mkdirErr)
	}

	snap, err := LoadSnapshot(ctx, subDir, LoadOptions{IncludeRemotes: true, Limit: 50})
	if err != nil {
		t.Fatalf("LoadSnapshot from subdir failed: %v", err)
	}
	if snap.HeadBranch != "main" {
		t.Fatalf("expected HeadBranch 'main', got %q", snap.HeadBranch)
	}
	if len(snap.Commits) != 5 {
		t.Fatalf("expected 5 rows (1 uncommitted + 4 commits), got %d", len(snap.Commits))
	}
	if !snap.Commits[0].IsUncommitted || snap.Commits[0].UncommittedCount != 2 {
		t.Fatalf("expected top row to be uncommitted with 2 files, got %+v", snap.Commits[0])
	}
	if snap.Graph.MaxCols < 2 {
		t.Fatalf("expected merged branch graph to use at least 2 lanes, got %d", snap.Graph.MaxCols)
	}

	// Verify uncommitted commit detail and untracked file diff.
	uncommittedDetail, err := LoadCommitDetail(ctx, snap.RepoRoot, UncommittedHash)
	if err != nil {
		t.Fatalf("LoadCommitDetail uncommitted failed: %v", err)
	}
	if len(uncommittedDetail.Files) != 2 {
		t.Fatalf("expected 2 uncommitted files, got %+v", uncommittedDetail.Files)
	}
	var untrackedFile FileChange
	for _, f := range uncommittedDetail.Files {
		if f.Path == "草稿.md" {
			untrackedFile = f
		}
	}
	if untrackedFile.Status != "?" {
		t.Fatalf("expected untracked 草稿.md with UTF-8 path, got %+v", uncommittedDetail.Files)
	}
	untrackedDiff, err := LoadFileDiff(ctx, snap.RepoRoot, UncommittedHash, untrackedFile)
	if err != nil {
		t.Fatalf("LoadFileDiff untracked failed: %v", err)
	}
	if len(untrackedDiff.Lines) < 2 {
		t.Fatalf("expected synthesized diff lines for untracked file, got %+v", untrackedDiff.Lines)
	}

	// Verify historical commit detail and diff on a non-merge commit.
	targetCommit := snap.Commits[2]
	detail, err := LoadCommitDetail(ctx, snap.RepoRoot, targetCommit.Hash)
	if err != nil {
		t.Fatalf("LoadCommitDetail historical failed: %v", err)
	}
	if len(detail.Files) == 0 {
		t.Fatalf("expected changed files in commit %s", targetCommit.ShortHash)
	}
	diff, err := LoadFileDiff(ctx, snap.RepoRoot, targetCommit.Hash, detail.Files[0])
	if err != nil {
		t.Fatalf("LoadFileDiff historical failed: %v", err)
	}
	if len(diff.Lines) == 0 {
		t.Fatalf("expected non-empty diff lines for %s", detail.Files[0].Path)
	}

	// Verify FilterCommits finds the tag and subject cleanly.
	filtered := FilterCommits(snap.Commits, "v0.1.0")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 commit matching tag v0.1.0, got %d", len(filtered))
	}
}

func TestFindRepoRoot_NonRepoReturnsErrNotRepository(t *testing.T) {
	_, lookErr := exec.LookPath("git")
	if lookErr != nil {
		t.Skip("git executable not available in test environment")
	}

	dir := t.TempDir()
	_, err := FindRepoRoot(context.Background(), dir)
	if !errors.Is(err, ErrNotRepository) {
		t.Fatalf("expected ErrNotRepository for temp dir, got %v", err)
	}
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
