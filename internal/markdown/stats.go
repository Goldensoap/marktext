// Package markdown implements pure-Go Markdown analysis, cursor-aware text
// formatting transforms, search/replace, and standalone HTML export.
package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stats summarizes document counts and cursor coordinates for the status bar.
type Stats struct {
	Words              int
	Characters         int // Excludes whitespace runes.
	CharactersWithWS   int // Total Unicode runes.
	Paragraphs         int
	Lines              int
	ReadingTimeMinutes int // Minimum 1 minute when Words > 0.
}

// ComputeStats calculates word, character, paragraph, and reading-time counts.
// CJK ideographs count as one word each so Chinese documents report accurate
// word counts rather than collapsing entire sentences into a single token.
func ComputeStats(text string) Stats {
	if text == "" {
		return Stats{Lines: 1}
	}

	var s Stats
	s.Lines = 1

	inLatinWord := false
	inNonEmptyLine := false
	prevLineNonEmpty := false

	for _, r := range text {
		s.CharactersWithWS++
		if r == '\n' {
			s.Lines++
			if inNonEmptyLine && !prevLineNonEmpty {
				s.Paragraphs++
			}
			prevLineNonEmpty = inNonEmptyLine
			inNonEmptyLine = false
			inLatinWord = false
			continue
		}
		if unicode.IsSpace(r) {
			inLatinWord = false
			continue
		}

		s.Characters++
		inNonEmptyLine = true

		if isCJKRune(r) {
			s.Words++
			inLatinWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\'' || r == '-' {
			if !inLatinWord {
				s.Words++
				inLatinWord = true
			}
			continue
		}
		inLatinWord = false
	}

	if inNonEmptyLine && !prevLineNonEmpty {
		s.Paragraphs++
	}
	if s.Words > 0 {
		// Average mixed Chinese/English reading speed of ~300 words per minute.
		s.ReadingTimeMinutes = max(1, (s.Words+299)/300)
	}
	return s
}

// LineCol converts a byte offset within text into 1-based line and rune column
// coordinates. Offsets past len(text) clamp to the end of text.
func LineCol(text string, byteOffset int) (line, col int) {
	if byteOffset < 0 {
		byteOffset = 0
	}
	if byteOffset > len(text) {
		byteOffset = len(text)
	}
	line = 1
	col = 1
	for i := 0; i < byteOffset; {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '\n' {
			line++
			col = 1
		} else if r != '\r' {
			col++
		}
		i += size
	}
	return line, col
}

// LineByteOffset returns the byte index of the start of 1-based targetLine.
func LineByteOffset(text string, targetLine int) int {
	if targetLine <= 1 {
		return 0
	}
	currentLine := 1
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			currentLine++
			if currentLine == targetLine {
				return i + 1
			}
		}
	}
	return len(text)
}

func isCJKRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}

// NormalizeLineEndings converts CRLF and standalone CR sequences to the
// requested line ending ("lf" or "crlf").
func NormalizeLineEndings(text, eol string) string {
	lf := strings.ReplaceAll(text, "\r\n", "\n")
	lf = strings.ReplaceAll(lf, "\r", "\n")
	if strings.EqualFold(eol, "crlf") {
		return strings.ReplaceAll(lf, "\n", "\r\n")
	}
	return lf
}
