package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
)

func TestManagerUntitledAndExactSavePreservation(t *testing.T) {
	i18n.SetLocale(i18n.LocaleZhCN)
	mgr := NewManager(config.EOLLF)

	first := mgr.Active()
	if first.Title() != "未命名-1" {
		t.Fatalf("expected Simplified Chinese untitled tab '未命名-1', got %q", first.Title())
	}

	dir := t.TempDir()
	samplePath := filepath.Join(dir, "preserve.md")
	original := "# 原始排版\n\n*   自定义空格列表\n"
	writeErr := os.WriteFile(samplePath, []byte(original), 0o644)
	if writeErr != nil {
		t.Fatalf("write sample: %v", writeErr)
	}

	// Opening into a clean empty untitled tab replaces the blank tab.
	opened, err := mgr.OpenFile(samplePath)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}
	if len(mgr.Tabs) != 1 {
		t.Fatalf("expected blank untitled tab to be replaced, got %d tabs", len(mgr.Tabs))
	}
	if opened.Modified() {
		t.Fatalf("freshly opened file must not be marked modified")
	}

	// Saving an untouched file preserves exact original Markdown formatting.
	saveErr := opened.SaveToDisk("", true, config.EOLLF)
	if saveErr != nil {
		t.Fatalf("SaveToDisk failed: %v", saveErr)
	}
	diskBytes, readErr := os.ReadFile(samplePath)
	if readErr != nil {
		t.Fatalf("read back: %v", readErr)
	}
	if string(diskBytes) != original {
		t.Fatalf("untouched file bytes mutated:\ngot:  %q\nwant: %q", string(diskBytes), original)
	}
}

func TestWYSIWYGAndSourceSynchronization(t *testing.T) {
	mgr := NewManager(config.EOLLF)
	tab := mgr.Active()

	// Edit in WYSIWYG mode and switch to Source mode.
	tab.Rich.InsertText("原生富文本输入")
	tab.Rich.SetHeading(2)
	tab.MarkRichEdited()
	if !tab.Modified() {
		t.Fatalf("expected tab modified after WYSIWYG edit")
	}

	tab.PrepareForMode(config.ModeSource)
	if !strings.Contains(tab.Source.Buffer.String(), "## 原生富文本输入") {
		t.Fatalf("expected source buffer synced from WYSIWYG, got %q", tab.Source.Buffer.String())
	}

	// Edit in Source mode and switch back to WYSIWYG Live mode.
	tab.Source.Buffer.Set("# 源码标题\n\n- [ ] 待办事项\n")
	ToggleTaskLine(tab, 3, true)
	if !strings.Contains(tab.Source.Buffer.String(), "- [x] 待办事项") {
		t.Fatalf("ToggleTaskLine failed, got %q", tab.Source.Buffer.String())
	}

	tab.PrepareForMode(config.ModeLive)
	if !strings.Contains(tab.Rich.Text().PlainText(), "源码标题") {
		t.Fatalf("expected WYSIWYG synced from source buffer, got %q", tab.Rich.Text().PlainText())
	}
}
