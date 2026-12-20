package markdown

import (
	"fmt"
	"strings"
)

// SelectionResult holds updated source text and the new selection byte bounds
// [SelStart, SelEnd] after a formatting operation.
type SelectionResult struct {
	Text     string
	SelStart int
	SelEnd   int
}

// ToggleInline wraps or unwraps the byte range [selStart, selEnd] with marker
// (e.g. "**", "*", "~~", "`", "=="). When the selection is empty, it inserts a
// paired marker and places the caret between them.
func ToggleInline(src string, selStart, selEnd int, marker string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	mLen := len(marker)

	// Unwrap when markers immediately surround the selection.
	if selStart >= mLen && selEnd+mLen <= len(src) &&
		src[selStart-mLen:selStart] == marker && src[selEnd:selEnd+mLen] == marker {
		out := src[:selStart-mLen] + src[selStart:selEnd] + src[selEnd+mLen:]
		return SelectionResult{
			Text:     out,
			SelStart: selStart - mLen,
			SelEnd:   selEnd - mLen,
		}
	}

	selected := src[selStart:selEnd]
	// Unwrap when the selection itself includes the surrounding markers.
	if len(selected) >= 2*mLen && strings.HasPrefix(selected, marker) && strings.HasSuffix(selected, marker) {
		inner := selected[mLen : len(selected)-mLen]
		out := src[:selStart] + inner + src[selEnd:]
		return SelectionResult{
			Text:     out,
			SelStart: selStart,
			SelEnd:   selStart + len(inner),
		}
	}

	out := src[:selStart] + marker + selected + marker + src[selEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: selStart + mLen,
		SelEnd:   selEnd + mLen,
	}
}

// SetHeading sets ATX heading level (1..6) on all lines touched by [selStart, selEnd],
// or strips existing ATX hashes when level == 0 (or already at that level).
func SetHeading(src string, selStart, selEnd, level int) SelectionResult {
	if level < 0 {
		level = 0
	}
	if level > 6 {
		level = 6
	}
	return transformSelectedLines(src, selStart, selEnd, func(_ int, line string) string {
		curLevel, body := stripATXPrefix(line)
		target := level
		if curLevel == level && level > 0 {
			target = 0
		}
		if target == 0 {
			return body
		}
		return strings.Repeat("#", target) + " " + body
	})
}

// ShiftHeading promotes (delta = -1, e.g. H3 -> H2) or demotes (delta = +1,
// e.g. H2 -> H3) headings on selected lines. Plain paragraphs become H2 when
// promoted and H1 when demoted into headings.
func ShiftHeading(src string, selStart, selEnd, delta int) SelectionResult {
	return transformSelectedLines(src, selStart, selEnd, func(_ int, line string) string {
		curLevel, body := stripATXPrefix(line)
		var next int
		switch {
		case curLevel == 0 && delta < 0:
			next = 1
		case curLevel == 0 && delta > 0:
			next = 2
		default:
			next = curLevel + delta
		}
		if next < 0 {
			next = 0
		}
		if next > 6 {
			next = 6
		}
		if next == 0 {
			return body
		}
		return strings.Repeat("#", next) + " " + body
	})
}

// ToggleLinePrefix toggles a block prefix such as "> ", "- ", or "- [ ] " across
// every line in [selStart, selEnd].
func ToggleLinePrefix(src string, selStart, selEnd int, prefix string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	lineStart, lineEnd := expandToFullLines(src, selStart, selEnd)
	lines := strings.Split(src[lineStart:lineEnd], "\n")

	allPrefixed := true
	for _, line := range lines {
		if strings.TrimSpace(line) == "" && len(lines) > 1 {
			continue
		}
		if !strings.HasPrefix(line, prefix) {
			allPrefixed = false
			break
		}
	}

	for i, line := range lines {
		if strings.TrimSpace(line) == "" && len(lines) > 1 {
			continue
		}
		if allPrefixed {
			lines[i] = strings.TrimPrefix(line, prefix)
		} else {
			lines[i] = prefix + line
		}
	}

	replaced := strings.Join(lines, "\n")
	out := src[:lineStart] + replaced + src[lineEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: lineStart,
		SelEnd:   lineStart + len(replaced),
	}
}

// ToggleOrderedList numbers or unnumbers the lines touched by [selStart, selEnd].
func ToggleOrderedList(src string, selStart, selEnd int) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	lineStart, lineEnd := expandToFullLines(src, selStart, selEnd)
	lines := strings.Split(src[lineStart:lineEnd], "\n")

	allOrdered := true
	for _, line := range lines {
		if strings.TrimSpace(line) == "" && len(lines) > 1 {
			continue
		}
		if _, ok := stripOrderedPrefix(line); !ok {
			allOrdered = false
			break
		}
	}

	num := 1
	for i, line := range lines {
		if strings.TrimSpace(line) == "" && len(lines) > 1 {
			continue
		}
		if allOrdered {
			body, _ := stripOrderedPrefix(line)
			lines[i] = body
		} else {
			body, _ := stripOrderedPrefix(line)
			lines[i] = fmt.Sprintf("%d. %s", num, body)
			num++
		}
	}

	replaced := strings.Join(lines, "\n")
	out := src[:lineStart] + replaced + src[lineEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: lineStart,
		SelEnd:   lineStart + len(replaced),
	}
}

// WrapCodeFence wraps the selection in a triple-backtick code block with an
// optional language info string.
func WrapCodeFence(src string, selStart, selEnd int, lang string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	selected := strings.Trim(src[selStart:selEnd], "\n")
	prefix := ""
	if selStart > 0 && src[selStart-1] != '\n' {
		prefix = "\n"
	}
	suffix := ""
	if selEnd < len(src) && src[selEnd] != '\n' {
		suffix = "\n"
	}
	openFence := "```" + strings.TrimSpace(lang) + "\n"
	closeFence := "\n```"
	block := prefix + openFence + selected + closeFence + suffix
	out := src[:selStart] + block + src[selEnd:]
	caretStart := selStart + len(prefix) + len(openFence)
	return SelectionResult{
		Text:     out,
		SelStart: caretStart,
		SelEnd:   caretStart + len(selected),
	}
}

// BuildTable generates a GFM pipe table with rows body rows (clamped >= 1) and
// cols columns (clamped >= 1).
func BuildTable(rows, cols int) string {
	rows = max(1, min(rows, 50))
	cols = max(1, min(cols, 20))

	var b strings.Builder
	b.WriteByte('|')
	for c := 1; c <= cols; c++ {
		fmt.Fprintf(&b, " 列 %d |", c)
	}
	b.WriteString("\n|")
	for range cols {
		b.WriteString(" :--- |")
	}
	for range rows {
		b.WriteString("\n|")
		for range cols {
			b.WriteString("      |")
		}
	}
	b.WriteByte('\n')
	return b.String()
}

// InsertLink wraps the selected text (or label when non-empty) as [text](url).
func InsertLink(src string, selStart, selEnd int, label, url string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	text := strings.TrimSpace(label)
	if text == "" {
		text = src[selStart:selEnd]
	}
	if text == "" {
		text = "链接文本"
	}
	if strings.TrimSpace(url) == "" {
		url = "https://"
	}
	snippet := fmt.Sprintf("[%s](%s)", text, strings.TrimSpace(url))
	out := src[:selStart] + snippet + src[selEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: selStart + 1,
		SelEnd:   selStart + 1 + len(text),
	}
}

// InsertImage inserts ![alt](path) at the selection.
func InsertImage(src string, selStart, selEnd int, alt, path string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	if strings.TrimSpace(alt) == "" {
		alt = src[selStart:selEnd]
	}
	if strings.TrimSpace(alt) == "" {
		alt = "图片描述"
	}
	snippet := fmt.Sprintf("![%s](%s)", alt, strings.TrimSpace(path))
	out := src[:selStart] + snippet + src[selEnd:]
	pos := selStart + len(snippet)
	return SelectionResult{Text: out, SelStart: pos, SelEnd: pos}
}

// ClearInlineFormat removes common inline Markdown wrappers from the selection.
func ClearInlineFormat(src string, selStart, selEnd int) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	selected := src[selStart:selEnd]
	replacer := strings.NewReplacer("**", "", "__", "", "~~", "", "==", "", "`", "", "*", "")
	cleaned := replacer.Replace(selected)
	out := src[:selStart] + cleaned + src[selEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: selStart,
		SelEnd:   selStart + len(cleaned),
	}
}

func transformSelectedLines(src string, selStart, selEnd int, fn func(idx int, line string) string) SelectionResult {
	selStart, selEnd = clampRange(len(src), selStart, selEnd)
	lineStart, lineEnd := expandToFullLines(src, selStart, selEnd)
	lines := strings.Split(src[lineStart:lineEnd], "\n")
	for i, line := range lines {
		cr := ""
		if strings.HasSuffix(line, "\r") {
			cr = "\r"
			line = strings.TrimSuffix(line, "\r")
		}
		lines[i] = fn(i, line) + cr
	}
	replaced := strings.Join(lines, "\n")
	out := src[:lineStart] + replaced + src[lineEnd:]
	return SelectionResult{
		Text:     out,
		SelStart: lineStart,
		SelEnd:   lineStart + len(replaced),
	}
}

func expandToFullLines(src string, selStart, selEnd int) (int, int) {
	start := selStart
	for start > 0 && src[start-1] != '\n' {
		start--
	}
	end := selEnd
	for end < len(src) && src[end] != '\n' {
		end++
	}
	return start, end
}

func stripATXPrefix(line string) (level int, body string) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || trimmed == "" || trimmed[0] != '#' {
		return 0, line
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n > 6 {
		return 0, line
	}
	rest := trimmed[n:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, line
	}
	return n, strings.TrimLeft(rest, " \t")
}

func stripOrderedPrefix(line string) (string, bool) {
	i := 0
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(line) {
		return line, false
	}
	if (line[i] == '.' || line[i] == ')') && line[i+1] == ' ' {
		return line[i+2:], true
	}
	return line, false
}

func clampRange(n, start, end int) (int, int) {
	start = max(0, min(start, n))
	end = max(0, min(end, n))
	if end < start {
		start, end = end, start
	}
	return start, end
}
