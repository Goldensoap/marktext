package markdown

import (
	"strings"
	"testing"
)

func TestComputeStatsCJKAware(t *testing.T) {
	src := "# 你好世界\n\nMarkText 原生编辑器 supports GFM.\n"
	stats := ComputeStats(src)
	// "你好世界" (4) + "MarkText" (1) + "原生编辑器" (5) + "supports" (1) + "GFM" (1) = 12 words.
	if stats.Words != 12 {
		t.Fatalf("expected 12 CJK+Latin words, got %d", stats.Words)
	}
	if stats.Paragraphs != 2 {
		t.Fatalf("expected 2 paragraphs, got %d", stats.Paragraphs)
	}
	if stats.ReadingTimeMinutes != 1 {
		t.Fatalf("expected 1 min reading time, got %d", stats.ReadingTimeMinutes)
	}
}

func TestExtractOutlineSkipsFrontMatterAndFences(t *testing.T) {
	src := strings.Join([]string{
		"---",
		"title: Ignored",
		"# Not a heading",
		"---",
		"# 一级标题",
		"```go",
		"# Code comment not heading",
		"```",
		"## **二级标题** ###",
		"Setext 二级",
		"---",
	}, "\n")

	headings := ExtractOutline(src)
	if len(headings) != 3 {
		t.Fatalf("expected 3 headings, got %d: %+v", len(headings), headings)
	}
	if headings[0].Level != 1 || headings[0].Text != "一级标题" {
		t.Fatalf("unexpected first heading: %+v", headings[0])
	}
	if headings[1].Level != 2 || headings[1].Text != "二级标题" {
		t.Fatalf("unexpected second heading: %+v", headings[1])
	}
	if headings[2].Level != 2 || headings[2].Text != "Setext 二级" {
		t.Fatalf("unexpected third heading: %+v", headings[2])
	}
}

func TestFormattingTransforms(t *testing.T) {
	res := ToggleInline("hello world", 6, 11, "**")
	if res.Text != "hello **world**" {
		t.Fatalf("ToggleInline wrap failed: %q", res.Text)
	}
	unwrapped := ToggleInline(res.Text, res.SelStart, res.SelEnd, "**")
	if unwrapped.Text != "hello world" {
		t.Fatalf("ToggleInline unwrap failed: %q", unwrapped.Text)
	}

	h2 := SetHeading("章节标题", 0, 4, 2)
	if h2.Text != "## 章节标题" {
		t.Fatalf("SetHeading failed: %q", h2.Text)
	}
	h1 := ShiftHeading(h2.Text, 0, len(h2.Text), -1)
	if h1.Text != "# 章节标题" {
		t.Fatalf("ShiftHeading promote failed: %q", h1.Text)
	}

	ordered := ToggleOrderedList("第一项\n第二项", 0, len("第一项\n第二项"))
	if ordered.Text != "1. 第一项\n2. 第二项" {
		t.Fatalf("ToggleOrderedList failed: %q", ordered.Text)
	}
}

func TestExportHTMLRendersChineseAndGFMStructures(t *testing.T) {
	md := "# 标题\n\n段落包含 **加粗** 与 [链接](https://example.com)。\n\n- [x] 已完成任务\n\n| 名称 | 状态 |\n| --- | --- |\n| MyGo | 原生 |\n"
	htmlOut := ExportHTML("测试文档", md, false)

	checks := []string{
		`<html lang="zh-CN">`,
		`<title>测试文档</title>`,
		`<h1>标题</h1>`,
		`<strong>加粗</strong>`,
		`<a href="https://example.com">链接</a>`,
		`<input type="checkbox" checked disabled>已完成任务`,
		`<table>`,
		`<th>名称</th>`,
		`<td>原生</td>`,
	}
	for _, needle := range checks {
		if !strings.Contains(htmlOut, needle) {
			t.Errorf("ExportHTML output missing %q\nFull HTML:\n%s", needle, htmlOut)
		}
	}
}
