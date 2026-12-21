package gitgraph

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrGitNotFound reports that no git executable is available on PATH.
	ErrGitNotFound = errors.New("git executable not found")
	// ErrNotRepository reports that the queried directory is outside any Git repository.
	ErrNotRepository = errors.New("not a git repository")
)

const (
	defaultCommitLimit = 250
	maxDiffLines       = 4000
	maxUntrackedBytes  = 256 * 1024
)

// FindRepoRoot resolves the top-level Git worktree directory enclosing dir.
// Returns ErrGitNotFound when git is not installed or ErrNotRepository when
// dir does not reside inside a Git working tree.
func FindRepoRoot(ctx context.Context, dir string) (string, error) {
	cleaned := strings.TrimSpace(dir)
	if cleaned == "" {
		return "", ErrNotRepository
	}
	_, lookErr := exec.LookPath("git")
	if lookErr != nil {
		return "", ErrGitNotFound
	}
	out, runErr := runGit(ctx, cleaned, "rev-parse", "--show-toplevel")
	if runErr != nil {
		return "", ErrNotRepository
	}
	root := strings.TrimSpace(out)
	if root == "" {
		return "", ErrNotRepository
	}
	return filepath.Clean(filepath.FromSlash(root)), nil
}

// LoadSnapshot queries read-only repository state, branches, uncommitted
// changes, and commit history for the repository enclosing dir.
func LoadSnapshot(ctx context.Context, dir string, opts LoadOptions) (*Snapshot, error) {
	root, err := FindRepoRoot(ctx, dir)
	if err != nil {
		return nil, err
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = defaultCommitLimit
	}

	headBranch, headHash, detached := loadHeadInfo(ctx, root)
	branches := loadBranches(ctx, root)
	uncommitted := loadUncommittedFiles(ctx, root, headHash)

	commits, hasMore, logErr := loadCommits(ctx, root, opts, limit, headHash)
	if logErr != nil {
		return nil, logErr
	}

	showUncommitted := len(uncommitted) > 0 && shouldIncludeUncommitted(opts.Branch, headBranch)
	if showUncommitted {
		var parents []string
		if headHash != "" {
			parents = []string{headHash}
		}
		synth := Commit{
			Hash:             UncommittedHash,
			ShortHash:        "*",
			Parents:          parents,
			AuthorName:       "*",
			AuthorDate:       time.Now(),
			IsUncommitted:    true,
			UncommittedCount: len(uncommitted),
		}
		commits = append([]Commit{synth}, commits...)
	}

	snap := &Snapshot{
		RepoRoot:         root,
		RepoName:         filepath.Base(root),
		HeadBranch:       headBranch,
		HeadHash:         headHash,
		DetachedHead:     detached,
		Branches:         branches,
		Commits:          commits,
		Graph:            ComputeLayout(commits),
		HasMore:          hasMore,
		UncommittedFiles: uncommitted,
		LoadedAt:         time.Now(),
	}
	return snap, nil
}

// LoadCommitDetail fetches full commit metadata and per-file diff statistics
// for hash, or working-tree status details when hash == UncommittedHash.
func LoadCommitDetail(ctx context.Context, repoRoot string, hash string) (*CommitDetail, error) {
	if hash == UncommittedHash {
		_, headHash, _ := loadHeadInfo(ctx, repoRoot)
		files := loadUncommittedFiles(ctx, repoRoot, headHash)
		var totalAdd, totalDel int
		for _, f := range files {
			totalAdd += f.Additions
			totalDel += f.Deletions
		}
		var parents []string
		if headHash != "" {
			parents = []string{headHash}
		}
		return &CommitDetail{
			Hash:           UncommittedHash,
			ShortHash:      "*",
			Parents:        parents,
			AuthorDate:     time.Now(),
			Files:          files,
			TotalAdditions: totalAdd,
			TotalDeletions: totalDel,
			IsUncommitted:  true,
		}, nil
	}

	metaFmt := "%H%x1f%h%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%cn%x1f%ce%x1f%ct%x1f%s%x1f%b"
	metaOut, err := runGit(ctx, repoRoot, "show", "--no-patch", "--format="+metaFmt, hash)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimRight(metaOut, "\r\n"), "\x1f")
	if len(fields) < 11 {
		return nil, fmt.Errorf("unexpected git show metadata format for %s", hash)
	}

	detail := &CommitDetail{
		Hash:           fields[0],
		ShortHash:      fields[1],
		Parents:        splitSpaceFields(fields[2]),
		AuthorName:     fields[3],
		AuthorEmail:    fields[4],
		AuthorDate:     parseUnixSeconds(fields[5]),
		CommitterName:  fields[6],
		CommitterEmail: fields[7],
		CommitterDate:  parseUnixSeconds(fields[8]),
		Subject:        fields[9],
		Body:           strings.TrimSpace(fields[10]),
	}

	files, filesErr := loadCommitFiles(ctx, repoRoot, hash, len(detail.Parents) > 1)
	if filesErr == nil {
		detail.Files = files
		for _, f := range files {
			detail.TotalAdditions += f.Additions
			detail.TotalDeletions += f.Deletions
		}
	}
	return detail, nil
}

// LoadFileDiff returns the parsed unified diff for one changed file in either
// a historical commit or the uncommitted working tree.
func LoadFileDiff(ctx context.Context, repoRoot string, commitHash string, file FileChange) (*FileDiff, error) {
	if commitHash == UncommittedHash {
		return loadUncommittedFileDiff(ctx, repoRoot, file)
	}

	args := []string{
		"show",
		"--first-parent",
		"-m",
		"--format=",
		"--patch",
		"--unified=3",
		"-M",
		commitHash,
		"--",
		file.Path,
	}
	if file.OldPath != "" && file.OldPath != file.Path {
		args = append(args, file.OldPath)
	}
	raw, err := runGit(ctx, repoRoot, args...)
	if err != nil {
		return nil, err
	}
	lines, binary, truncated := ParseUnifiedDiff(raw, maxDiffLines)
	return &FileDiff{
		Path:      file.Path,
		OldPath:   file.OldPath,
		Binary:    binary || file.Binary,
		Lines:     lines,
		Truncated: truncated,
	}, nil
}

func loadUncommittedFileDiff(ctx context.Context, repoRoot string, file FileChange) (*FileDiff, error) {
	if file.Status == "?" || file.UnstagedStatus == "?" {
		return loadUntrackedFileDiff(repoRoot, file)
	}

	_, headHash, _ := loadHeadInfo(ctx, repoRoot)
	var raw string
	var err error
	switch {
	case file.Staged && !file.Unstaged:
		raw, err = runGit(ctx, repoRoot, "diff", "--cached", "--unified=3", "-M", "--", file.Path)
	case !file.Staged && file.Unstaged:
		raw, err = runGit(ctx, repoRoot, "diff", "--unified=3", "-M", "--", file.Path)
	case headHash != "":
		raw, err = runGit(ctx, repoRoot, "diff", "--unified=3", "-M", "HEAD", "--", file.Path)
	default:
		raw, err = runGit(ctx, repoRoot, "diff", "--cached", "--unified=3", "-M", "--", file.Path)
	}
	if err != nil {
		return nil, err
	}
	lines, binary, truncated := ParseUnifiedDiff(raw, maxDiffLines)
	return &FileDiff{
		Path:      file.Path,
		OldPath:   file.OldPath,
		Binary:    binary || file.Binary,
		Lines:     lines,
		Truncated: truncated,
	}, nil
}

func loadUntrackedFileDiff(repoRoot string, file FileChange) (*FileDiff, error) {
	fullPath := filepath.Join(repoRoot, filepath.FromSlash(file.Path))
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}
	truncatedBytes := false
	if len(data) > maxUntrackedBytes {
		data = data[:maxUntrackedBytes]
		truncatedBytes = true
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return &FileDiff{Path: file.Path, Binary: true}, nil
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	rawLines := strings.Split(text, "\n")
	if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
		rawLines = rawLines[:len(rawLines)-1]
	}

	truncated := truncatedBytes
	if len(rawLines) > maxDiffLines {
		rawLines = rawLines[:maxDiffLines]
		truncated = true
	}

	lines := make([]DiffLine, 0, len(rawLines)+1)
	lines = append(lines, DiffLine{
		Kind: DiffHunk,
		Text: fmt.Sprintf("@@ -0,0 +1,%d @@", len(rawLines)),
	})
	for i, l := range rawLines {
		lines = append(lines, DiffLine{
			Kind:   DiffAdd,
			NewNum: i + 1,
			Text:   l,
		})
	}
	return &FileDiff{
		Path:      file.Path,
		Lines:     lines,
		Truncated: truncated,
	}, nil
}

func shouldIncludeUncommitted(branchFilter, headBranch string) bool {
	if branchFilter == "" {
		return true
	}
	if headBranch != "" && (branchFilter == headBranch || branchFilter == "refs/heads/"+headBranch) {
		return true
	}
	return branchFilter == "HEAD"
}

func loadHeadInfo(ctx context.Context, repoRoot string) (branch string, hash string, detached bool) {
	symOut, symErr := runGit(ctx, repoRoot, "symbolic-ref", "--short", "HEAD")
	if symErr == nil {
		branch = strings.TrimSpace(symOut)
	}
	hashOut, hashErr := runGit(ctx, repoRoot, "rev-parse", "--verify", "HEAD")
	if hashErr == nil {
		hash = strings.TrimSpace(hashOut)
	}
	if branch == "" && hash != "" {
		detached = true
	}
	return branch, hash, detached
}

func loadBranches(ctx context.Context, repoRoot string) []BranchOption {
	out, err := runGit(ctx, repoRoot,
		"for-each-ref",
		"--sort=-committerdate",
		"--format=%(refname)%09%(refname:short)%09%(HEAD)",
		"refs/heads",
		"refs/remotes",
	)
	if err != nil {
		return nil
	}
	var locals []BranchOption
	var remotes []BranchOption
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		fullRef := parts[0]
		shortRef := parts[1]
		isHead := strings.TrimSpace(parts[2]) == "*"
		if strings.HasSuffix(fullRef, "/HEAD") {
			continue
		}
		opt := BranchOption{
			Name:     shortRef,
			RefName:  fullRef,
			IsRemote: strings.HasPrefix(fullRef, "refs/remotes/"),
			IsHead:   isHead,
		}
		if opt.IsRemote {
			remotes = append(remotes, opt)
		} else if opt.IsHead {
			locals = append([]BranchOption{opt}, locals...)
		} else {
			locals = append(locals, opt)
		}
	}
	return append(locals, remotes...)
}

func loadCommits(ctx context.Context, repoRoot string, opts LoadOptions, limit int, headHash string) ([]Commit, bool, error) {
	args := []string{
		"log",
		"--topo-order",
		"--decorate=full",
		fmt.Sprintf("-n%d", limit+1),
		"--format=%x1e%H%x1f%h%x1f%P%x1f%an%x1f%ae%x1f%at%x1f%cn%x1f%ce%x1f%ct%x1f%D%x1f%s",
	}
	if opts.Branch != "" {
		args = append(args, opts.Branch)
	} else if opts.IncludeRemotes {
		args = append(args, "--all")
	} else {
		args = append(args, "--branches", "--tags", "--HEAD")
	}

	out, err := runGit(ctx, repoRoot, args...)
	if err != nil {
		// Newly initialized repos with zero commits exit non-zero on git log.
		if headHash == "" && isEmptyHistoryError(err) {
			return nil, false, nil
		}
		return nil, false, err
	}

	records := strings.Split(out, "\x1e")
	commits := make([]Commit, 0, min(len(records), limit))
	for _, rec := range records {
		rec = strings.TrimRight(rec, "\r\n")
		if rec == "" {
			continue
		}
		fields := strings.Split(rec, "\x1f")
		if len(fields) < 11 {
			continue
		}
		parents := splitSpaceFields(fields[2])
		refs, isHead := parseDecorations(fields[9])
		if fields[0] == headHash && headHash != "" {
			isHead = true
		}
		commits = append(commits, Commit{
			Hash:           fields[0],
			ShortHash:      fields[1],
			Parents:        parents,
			AuthorName:     fields[3],
			AuthorEmail:    fields[4],
			AuthorDate:     parseUnixSeconds(fields[5]),
			CommitterName:  fields[6],
			CommitterEmail: fields[7],
			CommitterDate:  parseUnixSeconds(fields[8]),
			Refs:           refs,
			Subject:        fields[10],
			IsHead:         isHead,
			IsMerge:        len(parents) > 1,
		})
	}

	hasMore := false
	if len(commits) > limit {
		hasMore = true
		commits = commits[:limit]
	}
	return commits, hasMore, nil
}

func loadUncommittedFiles(ctx context.Context, repoRoot string, headHash string) []FileChange {
	out, err := runGit(ctx, repoRoot, "status", "--porcelain=v1", "-uall")
	if err != nil {
		return nil
	}

	type statPair struct {
		add    int
		del    int
		binary bool
	}
	stats := make(map[string]statPair)
	if headHash != "" {
		statOut, statErr := runGit(ctx, repoRoot, "diff", "--numstat", "HEAD")
		if statErr == nil {
			for path, sp := range parseNumstatMap(statOut) {
				stats[path] = statPair{add: sp.add, del: sp.del, binary: sp.binary}
			}
		}
	} else {
		statOut, statErr := runGit(ctx, repoRoot, "diff", "--cached", "--numstat")
		if statErr == nil {
			for path, sp := range parseNumstatMap(statOut) {
				stats[path] = statPair{add: sp.add, del: sp.del, binary: sp.binary}
			}
		}
	}

	var files []FileChange
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 {
			continue
		}
		x := line[0]
		y := line[1]
		rawPath := line[3:]
		rawPath = unquoteGitPath(rawPath)

		var oldPath string
		path := rawPath
		if strings.Contains(rawPath, " -> ") {
			parts := strings.SplitN(rawPath, " -> ", 2)
			oldPath = unquoteGitPath(parts[0])
			path = unquoteGitPath(parts[1])
		}

		status := classifyPorcelainStatus(x, y)
		var stagedSt, unstagedSt string
		if x != ' ' && x != '?' {
			stagedSt = string(x)
		}
		if y != ' ' {
			unstagedSt = string(y)
		}
		fc := FileChange{
			Path:           path,
			OldPath:        oldPath,
			Status:         status,
			StagedStatus:   stagedSt,
			UnstagedStatus: unstagedSt,
			Staged:         x != ' ' && x != '?',
			Unstaged:       y != ' ' && y != '?',
		}
		if sp, ok := stats[path]; ok {
			fc.Additions = sp.add
			fc.Deletions = sp.del
			fc.Binary = sp.binary
		}
		files = append(files, fc)
	}
	return files
}

func loadCommitFiles(ctx context.Context, repoRoot string, hash string, isMerge bool) ([]FileChange, error) {
	statusArgs := []string{"diff-tree", "--no-commit-id", "-r", "--root", "-M", "--name-status"}
	numArgs := []string{"diff-tree", "--no-commit-id", "-r", "--root", "-M", "--numstat"}
	if isMerge {
		statusArgs = append(statusArgs, "--first-parent", "-m")
		numArgs = append(numArgs, "--first-parent", "-m")
	}
	statusArgs = append(statusArgs, hash)
	numArgs = append(numArgs, hash)

	statusOut, err := runGit(ctx, repoRoot, statusArgs...)
	if err != nil {
		return nil, err
	}
	numOut, _ := runGit(ctx, repoRoot, numArgs...)
	numMap := parseNumstatMap(numOut)

	var files []FileChange
	for _, line := range strings.Split(statusOut, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		code := parts[0]
		status := code[:1]
		var oldPath, path string
		if (status == "R" || status == "C") && len(parts) >= 3 {
			oldPath = parts[1]
			path = parts[2]
		} else {
			path = parts[1]
		}
		fc := FileChange{
			Path:    path,
			OldPath: oldPath,
			Status:  status,
		}
		if sp, ok := numMap[path]; ok {
			fc.Additions = sp.add
			fc.Deletions = sp.del
			fc.Binary = sp.binary
		}
		files = append(files, fc)
	}
	return files, nil
}

type numStatEntry struct {
	add    int
	del    int
	binary bool
}

func parseNumstatMap(out string) map[string]numStatEntry {
	res := make(map[string]numStatEntry)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		path := parts[len(parts)-1]
		path = normalizeRenameNumstatPath(path)
		if parts[0] == "-" && parts[1] == "-" {
			res[path] = numStatEntry{binary: true}
			continue
		}
		addN, _ := strconv.Atoi(parts[0])
		delN, _ := strconv.Atoi(parts[1])
		res[path] = numStatEntry{add: addN, del: delN}
	}
	return res
}

// normalizeRenameNumstatPath resolves git numstat rename notation such as
// "dir/{old.md => new.md}" or "old.md => new.md" to the destination path.
func normalizeRenameNumstatPath(raw string) string {
	if !strings.Contains(raw, " => ") {
		return raw
	}
	openIdx := strings.Index(raw, "{")
	closeIdx := strings.Index(raw, "}")
	if openIdx >= 0 && closeIdx > openIdx {
		prefix := raw[:openIdx]
		suffix := raw[closeIdx+1:]
		inner := raw[openIdx+1 : closeIdx]
		parts := strings.SplitN(inner, " => ", 2)
		if len(parts) == 2 {
			combined := prefix + parts[1] + suffix
			return strings.ReplaceAll(combined, "//", "/")
		}
	}
	parts := strings.SplitN(raw, " => ", 2)
	return parts[1]
}

// ParseUnifiedDiff converts raw `git diff` / `git show --patch` output into
// line-numbered structured diff lines capped at maxLines.
func ParseUnifiedDiff(raw string, maxLines int) (lines []DiffLine, binary bool, truncated bool) {
	if maxLines <= 0 {
		maxLines = maxDiffLines
	}
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.TrimSpace(text) == "" {
		return nil, false, false
	}

	var oldNum, newNum int
	inHunk := false

	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Binary files ") || strings.HasPrefix(line, "GIT binary patch") {
			binary = true
			lines = append(lines, DiffLine{Kind: DiffMeta, Text: line})
			continue
		}
		if len(lines) >= maxLines {
			truncated = true
			break
		}

		switch {
		case strings.HasPrefix(line, "@@ "):
			oStart, nStart, ok := parseHunkHeader(line)
			if ok {
				oldNum = oStart
				newNum = nStart
				inHunk = true
			}
			lines = append(lines, DiffLine{Kind: DiffHunk, Text: line})
		case !inHunk:
			// Skip empty trailing newline outside hunks.
			if line == "" {
				continue
			}
			lines = append(lines, DiffLine{Kind: DiffMeta, Text: line})
		case strings.HasPrefix(line, "+"):
			lines = append(lines, DiffLine{Kind: DiffAdd, NewNum: newNum, Text: line[1:]})
			newNum++
		case strings.HasPrefix(line, "-"):
			lines = append(lines, DiffLine{Kind: DiffDel, OldNum: oldNum, Text: line[1:]})
			oldNum++
		case strings.HasPrefix(line, " "):
			lines = append(lines, DiffLine{Kind: DiffContext, OldNum: oldNum, NewNum: newNum, Text: line[1:]})
			oldNum++
			newNum++
		case strings.HasPrefix(line, `\ `):
			lines = append(lines, DiffLine{Kind: DiffMeta, Text: line})
		case strings.HasPrefix(line, "diff --git "):
			inHunk = false
			lines = append(lines, DiffLine{Kind: DiffMeta, Text: line})
		default:
			if line == "" {
				continue
			}
			lines = append(lines, DiffLine{Kind: DiffContext, OldNum: oldNum, NewNum: newNum, Text: line})
			oldNum++
			newNum++
		}
	}
	return lines, binary, truncated
}

func parseHunkHeader(line string) (oldStart int, newStart int, ok bool) {
	// Format: "@@ -oldStart[,oldCount] +newStart[,newCount] @@..."
	rest := strings.TrimPrefix(line, "@@ ")
	end := strings.Index(rest, " @@")
	if end < 0 {
		return 0, 0, false
	}
	ranges := strings.Fields(rest[:end])
	if len(ranges) < 2 {
		return 0, 0, false
	}
	o, oOK := parseRangeStart(ranges[0], '-')
	n, nOK := parseRangeStart(ranges[1], '+')
	if !oOK || !nOK {
		return 0, 0, false
	}
	return o, n, true
}

func parseRangeStart(token string, prefix byte) (int, bool) {
	if len(token) < 2 || token[0] != prefix {
		return 0, false
	}
	body := token[1:]
	if comma := strings.IndexByte(body, ','); comma >= 0 {
		body = body[:comma]
	}
	v, err := strconv.Atoi(body)
	if err != nil {
		return 0, false
	}
	return v, true
}

func parseDecorations(raw string) ([]Ref, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, false
	}
	tokens := strings.Split(trimmed, ", ")
	refs := make([]Ref, 0, len(tokens))
	isHeadCommit := false

	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if strings.HasPrefix(tok, "HEAD -> ") {
			isHeadCommit = true
			target := strings.TrimPrefix(tok, "HEAD -> ")
			name := strings.TrimPrefix(target, "refs/heads/")
			refs = append(refs, Ref{
				Name:     name,
				FullName: target,
				Kind:     RefLocalBranch,
				IsHead:   true,
			})
			continue
		}
		if tok == "HEAD" {
			isHeadCommit = true
			refs = append(refs, Ref{
				Name:     "HEAD",
				FullName: "HEAD",
				Kind:     RefHead,
				IsHead:   true,
			})
			continue
		}
		if strings.HasPrefix(tok, "tag: ") {
			target := strings.TrimPrefix(tok, "tag: ")
			name := strings.TrimPrefix(target, "refs/tags/")
			refs = append(refs, Ref{
				Name:     name,
				FullName: target,
				Kind:     RefTag,
			})
			continue
		}
		if strings.HasPrefix(tok, "refs/heads/") {
			refs = append(refs, Ref{
				Name:     strings.TrimPrefix(tok, "refs/heads/"),
				FullName: tok,
				Kind:     RefLocalBranch,
			})
			continue
		}
		if strings.HasPrefix(tok, "refs/remotes/") {
			if strings.HasSuffix(tok, "/HEAD") {
				continue
			}
			short := strings.TrimPrefix(tok, "refs/remotes/")
			remote := ""
			if slash := strings.IndexByte(short, '/'); slash >= 0 {
				remote = short[:slash]
			}
			refs = append(refs, Ref{
				Name:     short,
				FullName: tok,
				Kind:     RefRemoteBranch,
				Remote:   remote,
			})
			continue
		}
		if tok == "refs/stash" {
			refs = append(refs, Ref{
				Name:     "stash",
				FullName: tok,
				Kind:     RefStash,
			})
			continue
		}
	}

	slices.SortStableFunc(refs, func(a, b Ref) int {
		pa := refSortPriority(a)
		pb := refSortPriority(b)
		if pa != pb {
			return pa - pb
		}
		return strings.Compare(a.Name, b.Name)
	})
	return refs, isHeadCommit
}

func refSortPriority(r Ref) int {
	if r.IsHead {
		return 0
	}
	switch r.Kind {
	case RefHead:
		return 0
	case RefLocalBranch:
		return 1
	case RefRemoteBranch:
		return 2
	case RefTag:
		return 3
	case RefStash:
		return 4
	default:
		return 5
	}
}

func classifyPorcelainStatus(x, y byte) string {
	if x == '?' && y == '?' {
		return "?"
	}
	if x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D') {
		return "U"
	}
	if x == 'R' || y == 'R' {
		return "R"
	}
	if x == 'C' || y == 'C' {
		return "C"
	}
	if x == 'A' || y == 'A' {
		return "A"
	}
	if x == 'D' || y == 'D' {
		return "D"
	}
	return "M"
}

func unquoteGitPath(p string) string {
	if len(p) >= 2 && p[0] == '"' && p[len(p)-1] == '"' {
		unquoted, err := strconv.Unquote(p)
		if err == nil {
			return unquoted
		}
	}
	return p
}

func splitSpaceFields(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.Fields(s)
}

func parseUnixSeconds(s string) time.Time {
	sec, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

func isEmptyHistoryError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "does not have any commits yet") ||
		strings.Contains(msg, "bad default revision") ||
		strings.Contains(msg, "ambiguous argument 'head'")
}

// runGit executes a read-only git command with core.quotepath disabled for
// readable UTF-8/CJK paths and optional locks turned off to avoid lock contention.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	fullArgs := make([]string, 0, len(args)+4)
	fullArgs = append(fullArgs, "-C", dir, "-c", "core.quotepath=false")
	fullArgs = append(fullArgs, args...)

	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	configureCommand(cmd)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	if runErr != nil {
		errText := strings.TrimSpace(stderr.String())
		if errText != "" {
			return "", fmt.Errorf("git %s: %s", args[0], errText)
		}
		return "", runErr
	}
	return stdout.String(), nil
}
