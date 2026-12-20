package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadTreeCreateAndSearch(t *testing.T) {
	root := t.TempDir()

	subDir, err := CreateSubfolder(root, "docs")
	if err != nil {
		t.Fatalf("CreateSubfolder: %v", err)
	}
	note1, err := CreateMarkdownFile(root, "readme")
	if err != nil {
		t.Fatalf("CreateMarkdownFile: %v", err)
	}
	if filepath.Ext(note1) != ".md" {
		t.Fatalf("expected .md auto-extension, got %q", note1)
	}
	note2, err := CreateMarkdownFile(subDir, "guide.md")
	if err != nil {
		t.Fatalf("CreateMarkdownFile nested: %v", err)
	}

	_ = os.WriteFile(note1, []byte("# 项目说明\n默认使用简体中文界面。\n"), 0o644)
	_ = os.WriteFile(note2, []byte("# 开发指南\n基于 MyGo 原生渲染，默认简体中文。\n"), 0o644)

	tree, err := LoadTree(root, nil)
	if err != nil {
		t.Fatalf("LoadTree: %v", err)
	}
	if len(tree.Children) != 2 || !tree.Children[0].IsDir || tree.Children[0].Name != "docs" {
		t.Fatalf("expected directories sorted before files, got %+v", tree.Children)
	}

	results, err := SearchFolder(root, "简体中文", false)
	if err != nil {
		t.Fatalf("SearchFolder: %v", err)
	}
	if results.MatchedFiles != 2 || results.TotalMatches != 2 {
		t.Fatalf("expected 2 matches across 2 files, got %+v", results)
	}
}
