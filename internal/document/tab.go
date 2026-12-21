// Package document manages open Markdown editor tabs, bridging MarkText's
// WYSIWYG rich-text view (ui/richtext) and source/split buffer (ui/editor)
// without mutating untouched file formatting on disk.
package document

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
	mdutil "github.com/marktext/marktext/internal/markdown"
)

// Tab holds the buffers, metadata, and per-tab render state for one open
// Markdown document.
type Tab struct {
	ID            int
	FilePath      string // Empty for unsaved untitled documents.
	UntitledIndex int    // 1-based counter shown on untitled tabs.
	Source        *editor.State
	Rich          *richtext.Document
	Preview       markdown.Options
	LastSavedAt   time.Time
	LastEditedAt  time.Time

	// sourceFromRich marks that WYSIWYG edits occurred since Source.Buffer was
	// last synchronized; richFromSource marks the reverse direction.
	sourceFromRich bool
	richFromSource bool
	richDirty      bool
	lastBufVersion string
}

// NewTab creates an initialized Tab holding content. When filePath is empty,
// untitledIndex labels the tab ("未命名-1").
func NewTab(id int, filePath string, untitledIndex int, content string, defaultEOL string) *Tab {
	buf := editor.NewBuffer(content)
	langName := "untitled.md"
	if filePath != "" {
		langName = filepath.Base(filePath)
	}
	buf.SetLanguage(editor.LanguageFor(langName))
	if filePath == "" {
		if strings.EqualFold(defaultEOL, config.EOLCRLF) {
			buf.SetLineEnding("\r\n")
		} else {
			buf.SetLineEnding("\n")
		}
		buf.MarkSaved()
	}

	srcState := &editor.State{
		Buffer:         buf,
		Indent:         editor.IndentSpaces,
		KeepScrollbars: false,
	}
	richDoc := richtext.NewDocument(richtext.ParseMarkdown(buf.String()))
	richDoc.SetSelection(0, 0)

	return &Tab{
		ID:             id,
		FilePath:       filePath,
		UntitledIndex:  untitledIndex,
		Source:         srcState,
		Rich:           richDoc,
		lastBufVersion: buf.String(),
	}
}

// Title returns the tab label (file base name or localized "未命名-N").
func (t *Tab) Title() string {
	if t.FilePath != "" {
		return filepath.Base(t.FilePath)
	}
	if t.UntitledIndex > 0 {
		return fmt.Sprintf("%s-%d", i18n.T().Tabs.Untitled, t.UntitledIndex)
	}
	return i18n.T().Tabs.Untitled
}

// Modified reports whether the tab has unsaved edits in either WYSIWYG or
// source mode.
func (t *Tab) Modified() bool {
	if t.richDirty {
		return true
	}
	return t.Source.Buffer.Modified()
}

// MarkRichEdited records that an edit or formatting command changed the WYSIWYG
// document, scheduling synchronization back to the source buffer when needed.
func (t *Tab) MarkRichEdited() {
	t.sourceFromRich = true
	t.richDirty = true
	t.LastEditedAt = time.Now()
}

// HasUnrecordedSourceChanges reports whether Source.Buffer's text differs from
// the last recorded source snapshot without mutating tab state.
func (t *Tab) HasUnrecordedSourceChanges() bool {
	return t.Source.Buffer.String() != t.lastBufVersion
}

// RecordSourceChanges marks pending Source.Buffer edits so switching back to
// WYSIWYG mode reparses the updated Markdown text.
func (t *Tab) RecordSourceChanges() {
	cur := t.Source.Buffer.String()
	if cur == t.lastBufVersion {
		return
	}
	t.lastBufVersion = cur
	t.richFromSource = true
	t.LastEditedAt = time.Now()
}

// SyncToSource flushes pending WYSIWYG edits into Source.Buffer as an undoable
// edit when WYSIWYG has diverged. Untouched documents keep their exact bytes.
func (t *Tab) SyncToSource() {
	if !t.sourceFromRich {
		return
	}
	md := t.Rich.Text().Markdown()
	if md != "" && !strings.HasSuffix(md, "\n") {
		md += "\n"
	}
	if t.Source.Buffer.String() != md {
		t.Source.Buffer.Set(md)
	}
	t.lastBufVersion = t.Source.Buffer.String()
	t.sourceFromRich = false
}

// SyncToRich reparses Source.Buffer into the WYSIWYG document when source edits
// occurred since WYSIWYG was last active.
func (t *Tab) SyncToRich() {
	if t.HasUnrecordedSourceChanges() {
		t.RecordSourceChanges()
	}
	if !t.richFromSource {
		return
	}
	t.Rich.SetText(richtext.ParseMarkdown(t.Source.Buffer.String()))
	t.Rich.SetSelection(0, 0)
	t.richFromSource = false
}

// PrepareForMode ensures the buffer backing mode holds the latest document text.
func (t *Tab) PrepareForMode(mode string) {
	switch mode {
	case config.ModeLive:
		t.SyncToRich()
	default:
		t.SyncToSource()
	}
}

// Markdown returns the authoritative Markdown source text of the tab without
// discarding untouched source formatting.
func (t *Tab) Markdown() string {
	if t.sourceFromRich {
		md := t.Rich.Text().Markdown()
		if md != "" && !strings.HasSuffix(md, "\n") {
			md += "\n"
		}
		return md
	}
	return t.Source.Buffer.String()
}

// ApplySourceTransform runs a pure selection transform against Source.Buffer and
// propagates the change to WYSIWYG on next switch.
func (t *Tab) ApplySourceTransform(fn func(src string, start, end int) mdutil.SelectionResult) {
	t.SyncToSource()
	src := t.Source.Buffer.String()
	sel := t.Source.Selection()
	res := fn(src, sel.Start(), sel.End())
	if res.Text != src {
		t.Source.Buffer.Set(res.Text)
	}
	t.Source.Select(res.SelStart, res.SelEnd)
	t.lastBufVersion = t.Source.Buffer.String()
	t.richFromSource = true
	t.LastEditedAt = time.Now()
}

// SaveToDisk writes the tab's authoritative Markdown content to targetPath
// (or t.FilePath when targetPath is empty) and resets dirty flags.
func (t *Tab) SaveToDisk(targetPath string, ensureTrailingNewline bool, defaultEOL string) error {
	t.SyncToSource()
	dest := strings.TrimSpace(targetPath)
	if dest == "" {
		dest = t.FilePath
	}
	if dest == "" {
		return os.ErrInvalid
	}

	content := t.Source.Buffer.String()
	if ensureTrailingNewline && content != "" && !strings.HasSuffix(content, "\n") {
		t.Source.Buffer.Edit(editor.Edit{
			Start: len(content),
			End:   len(content),
			Text:  "\n",
		})
		t.lastBufVersion = t.Source.Buffer.String()
	}

	eol := t.Source.Buffer.LineEnding()
	if eol == "" {
		if strings.EqualFold(defaultEOL, config.EOLCRLF) {
			eol = "\r\n"
		} else {
			eol = "\n"
		}
	}
	wire := mdutil.NormalizeLineEndings(t.Source.Buffer.String(), ternaryEOL(eol))

	mkdirErr := os.MkdirAll(filepath.Dir(dest), 0o755)
	if mkdirErr != nil {
		return mkdirErr
	}
	writeErr := os.WriteFile(dest, []byte(wire), 0o644)
	if writeErr != nil {
		return writeErr
	}

	t.FilePath = filepath.Clean(dest)
	t.Source.Buffer.SetLanguage(editor.LanguageFor(filepath.Base(t.FilePath)))
	t.Source.Buffer.MarkSaved()
	t.richDirty = false
	t.LastSavedAt = time.Now()
	return nil
}

func ternaryEOL(raw string) string {
	if raw == "\r\n" {
		return config.EOLCRLF
	}
	return config.EOLLF
}
