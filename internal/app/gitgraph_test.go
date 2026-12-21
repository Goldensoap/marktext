package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
)

func TestHeadlessNativeUI_GitGraphEmptyAndNonRepoStates(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	editorApp := New("", config.Default())
	tt := ui.NewTester(editorApp.View, 1280, 820)

	// Clicking the 4th sidebar rail button switches to Source Control and leaves
	// the main Markdown editor intact when no folder is open.
	clickErr := tt.Click("Git 图谱")
	if clickErr != nil {
		t.Fatalf("click Git 图谱 sidebar rail icon: %v", clickErr)
	}
	if editorApp.Prefs.SidebarTab != config.SidebarGit {
		t.Fatalf("expected SidebarTab %q, got %q", config.SidebarGit, editorApp.Prefs.SidebarTab)
	}
	if editorApp.Git.Expanded {
		t.Fatalf("expected main editor to stay active when no folder is open")
	}
	if !tt.HasText("源代码管理") || !tt.HasText("尚未打开文件夹") {
		t.Fatalf("expected no-folder prompt in Source Control sidebar, visible: %v", tt.Texts())
	}

	// Opening a plain non-Git directory renders the non-repository state without
	// hijacking the main workspace.
	_, lookErr := exec.LookPath("git")
	if lookErr != nil {
		t.Skip("git executable not available in test environment")
	}
	plainDir := t.TempDir()
	openErr := editorApp.OpenFolderPath(plainDir)
	if openErr != nil {
		t.Fatalf("open non-git folder: %v", openErr)
	}
	tt.Frame()
	if editorApp.Git.Expanded {
		t.Fatalf("expected main editor to stay active for non-git folder")
	}
	if !tt.HasText("当前文件夹不是 Git 仓库") {
		t.Fatalf("expected not-a-git-repo message, visible: %v", tt.Texts())
	}
}

func TestHeadlessNativeUI_SourceControlSidebarAndMainGitGraph(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })
	_, lookErr := exec.LookPath("git")
	if lookErr != nil {
		t.Skip("git executable not available in test environment")
	}

	repo := t.TempDir()
	runGitCmd(t, repo, "init", "-b", "main")
	runGitCmd(t, repo, "config", "user.name", "MarkText Dev")
	runGitCmd(t, repo, "config", "user.email", "dev@marktext.local")

	notePath := filepath.Join(repo, "笔记.md")
	writeTestFile(t, notePath, "# 初始笔记\n\n第一段正文。\n")
	runGitCmd(t, repo, "add", ".")
	runGitCmd(t, repo, "commit", "-m", "初始笔记提交")

	runGitCmd(t, repo, "checkout", "-b", "docs/outline")
	writeTestFile(t, filepath.Join(repo, "大纲.md"), "# 项目大纲\n\n- 原生 Git 图谱\n")
	runGitCmd(t, repo, "add", ".")
	runGitCmd(t, repo, "commit", "-m", "新增大纲文档")

	runGitCmd(t, repo, "checkout", "main")
	writeTestFile(t, notePath, "# 初始笔记\n\n第一段正文。\n\n新增段落内容。\n")
	runGitCmd(t, repo, "add", ".")
	runGitCmd(t, repo, "commit", "-m", "补充主分支笔记")
	runGitCmd(t, repo, "merge", "--no-ff", "docs/outline", "-m", "合并大纲分支")
	runGitCmd(t, repo, "tag", "v1.0.0")

	// Prepare one staged file, one unstaged modification, and one untracked file.
	stagedPath := filepath.Join(repo, "暂存说明.md")
	writeTestFile(t, stagedPath, "# 暂存区内容\n\n已暂存行。\n")
	runGitCmd(t, repo, "add", "暂存说明.md")
	writeTestFile(t, notePath, "# 初始笔记\n\n第一段正文。\n\n新增段落内容。\n\n未暂存修改。\n")
	writeTestFile(t, filepath.Join(repo, "新草稿.md"), "# 新草稿内容\n")

	editorApp := New("", config.Default())
	openErr := editorApp.OpenFolderPath(repo)
	if openErr != nil {
		t.Fatalf("open git repo folder: %v", openErr)
	}

	tt := ui.NewTester(editorApp.View, 1360, 860)

	// Clicking the Git rail icon shows VS Code-style Source Control in the sidebar
	// and automatically opens the full-width Git Graph in the main workspace.
	clickGitErr := tt.Click("Git 图谱")
	if clickGitErr != nil {
		t.Fatalf("click Git 图谱 icon: %v", clickGitErr)
	}
	if editorApp.Git.Status != gitStatusReady {
		t.Fatalf("expected git status ready, got %v (err=%q)", editorApp.Git.Status, editorApp.Git.ErrorMsg)
	}
	if !editorApp.Git.Expanded {
		t.Fatalf("expected main workspace Git Graph to open automatically for a Git repo")
	}

	for _, expected := range []string{
		"源代码管理", "只读", "暂存的更改", "更改", "暂存说明.md", "笔记.md", "新草稿.md",
		"返回编辑器", "显示远程分支", "图谱", "描述", "日期", "作者", "提交",
		"未提交的更改 (3)", "合并大纲分支", "初始笔记提交",
	} {
		if !tt.HasText(expected) {
			t.Fatalf("expected VS Code-style Git UI text %q, visible: %v", expected, tt.Texts())
		}
	}

	// Clicking a staged file in the Source Control sidebar loads its staged diff in main pane.
	stagedClickErr := tt.Click("暂存说明.md")
	if stagedClickErr != nil {
		t.Fatalf("click staged file in sidebar: %v", stagedClickErr)
	}
	if editorApp.Git.SelectedDiffScope != gitDiffScopeStaged || !tt.HasText("已暂存行。") {
		t.Fatalf("expected staged diff rendered for 暂存说明.md, visible: %v", tt.Texts())
	}

	// Clicking an untracked file in the sidebar Changes section shows its diff.
	untrackedClickErr := tt.Click("新草稿.md")
	if untrackedClickErr != nil {
		t.Fatalf("click untracked file in sidebar: %v", untrackedClickErr)
	}
	if !tt.HasText("# 新草稿内容") {
		t.Fatalf("expected untracked file diff rendered for 新草稿.md, visible: %v", tt.Texts())
	}

	// Clicking a historical commit row in the main Git Graph opens its commit details & diff.
	commitClickErr := tt.Click("补充主分支笔记")
	if commitClickErr != nil {
		t.Fatalf("click commit row in main Git Graph: %v", commitClickErr)
	}
	if editorApp.Git.Detail == nil || editorApp.Git.Detail.Subject != "补充主分支笔记" {
		t.Fatalf("expected detail loaded for 补充主分支笔记, got %+v", editorApp.Git.Detail)
	}
	if !tt.HasText("新增段落内容。") {
		t.Fatalf("expected historical diff line visible, texts: %v", tt.Texts())
	}

	// Clicking Copy Commit Hash records the full 40-char hash without mutating the repo.
	copyErr := tt.Click("复制 Commit Hash")
	if copyErr != nil {
		t.Fatalf("click 复制 Commit Hash: %v", copyErr)
	}
	if len(editorApp.Git.LastCopied) != 40 || editorApp.Git.LastCopied != editorApp.Git.Detail.Hash {
		t.Fatalf("expected copied full hash %q, got %q", editorApp.Git.Detail.Hash, editorApp.Git.LastCopied)
	}

	// Verify dark theme + English locale render cleanly.
	editorApp.ActionSetTheme("tokyo-night")
	editorApp.ActionSetLanguage(i18n.LocaleEn)
	tt.Frame()
	if !tt.HasText("Source Control") || !tt.HasText("Staged Changes") || !tt.HasText("Show Remote Branches") {
		t.Fatalf("expected English Source Control & Git Graph labels, visible: %v", tt.Texts())
	}

	// Switch back to Chinese, open a file into the editor, and verify editor returns.
	editorApp.ActionSetLanguage(i18n.LocaleZhCN)
	tt.Frame()
	editorApp.OpenGitFileInEditor("笔记.md")
	tt.Frame()
	if editorApp.Git.Expanded {
		t.Fatalf("expected main workspace to return to editor after opening 笔记.md")
	}
	if active := editorApp.Docs.Active(); active == nil || !strings.HasSuffix(active.FilePath, "笔记.md") {
		t.Fatalf("expected active tab to be 笔记.md, got %+v", active)
	}

	// Re-open Git Graph from the Source Control header button, then close via "返回编辑器".
	reOpenErr := tt.Click("打开 Git 图谱")
	if reOpenErr != nil {
		t.Fatalf("click 打开 Git 图谱: %v", reOpenErr)
	}
	if !editorApp.Git.Expanded {
		t.Fatalf("expected Git.Expanded true after clicking 打开 Git 图谱")
	}
	backErr := tt.Click("返回编辑器")
	if backErr != nil {
		t.Fatalf("click 返回编辑器: %v", backErr)
	}
	if editorApp.Git.Expanded {
		t.Fatalf("expected Git.Expanded false after clicking 返回编辑器")
	}
}

func runGitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
