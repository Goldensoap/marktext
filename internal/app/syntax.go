package app

import (
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/marktext/marktext/internal/theme"
)

var syntaxKeywords = map[string]struct{}{
	"break": {}, "case": {}, "catch": {}, "class": {}, "const": {}, "continue": {},
	"def": {}, "default": {}, "defer": {}, "elif": {}, "else": {}, "enum": {},
	"export": {}, "extends": {}, "false": {}, "finally": {}, "fn": {}, "for": {},
	"from": {}, "func": {}, "function": {}, "go": {}, "if": {}, "impl": {},
	"import": {}, "in": {}, "interface": {}, "let": {}, "map": {}, "match": {},
	"new": {}, "nil": {}, "None": {}, "null": {}, "package": {}, "pub": {},
	"range": {}, "return": {}, "select": {}, "self": {}, "static": {}, "struct": {},
	"switch": {}, "this": {}, "throw": {}, "true": {}, "True": {}, "False": {},
	"try": {}, "type": {}, "typeof": {}, "undefined": {}, "use": {}, "var": {},
	"void": {}, "while": {}, "async": {}, "await": {},
}

// highlightCodeBlockSpans applies lightweight syntax coloring to fenced code
// block paragraphs in the WYSIWYG richtext editor so code cards mirror
// MarkText's highlighted code blocks without requiring a full parser per frame.
func highlightCodeBlockSpans(pal theme.Palette) func(p int, style richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
	kwColor := toUIColor(pal.SyntaxKeyword)
	strColor := toUIColor(pal.SyntaxString)
	fnColor := toUIColor(pal.SyntaxFunc)
	numColor := toUIColor(pal.SyntaxNumber)
	cmtColor := toUIColor(pal.SyntaxComment)
	baseColor := toUIColor(pal.CodeBlockFg)

	return func(_ int, style richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
		if !style.CodeBlock || len(spans) == 0 {
			return spans
		}
		out := make([]ui.Span, 0, len(spans)*3)
		for _, sp := range spans {
			out = append(out, tokenizeCodeSpan(sp, baseColor, kwColor, strColor, fnColor, numColor, cmtColor)...)
		}
		return out
	}
}

func tokenizeCodeSpan(base ui.Span, defaultCol, kwCol, strCol, fnCol, numCol, cmtCol ui.Color) []ui.Span {
	src := base.Text
	if src == "" {
		return []ui.Span{base}
	}
	var out []ui.Span
	emit := func(text string, col ui.Color, italic bool) {
		if text == "" {
			return
		}
		s := base
		s.Text = text
		s.Color = col
		if italic {
			s.Italic = true
		}
		out = append(out, s)
	}

	i := 0
	n := len(src)
	for i < n {
		ch := src[i]

		// Line comment: // or #
		if (ch == '/' && i+1 < n && src[i+1] == '/') || (ch == '#' && (i == 0 || src[i-1] == ' ' || src[i-1] == '\t')) {
			emit(src[i:], cmtCol, true)
			break
		}

		// Quoted string literal: '...', "...", or `...`
		if ch == '\'' || ch == '"' || ch == '`' {
			quote := ch
			start := i
			i++
			for i < n {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == quote {
					i++
					break
				}
				i++
			}
			emit(src[start:i], strCol, false)
			continue
		}

		// Numeric literal.
		if ch >= '0' && ch <= '9' && (i == 0 || !isIdentRune(rune(src[i-1]))) {
			start := i
			i++
			for i < n && (src[i] == '.' || src[i] == '_' || src[i] == 'x' || src[i] == 'X' ||
				(src[i] >= '0' && src[i] <= '9') ||
				(src[i] >= 'a' && src[i] <= 'f') ||
				(src[i] >= 'A' && src[i] <= 'F')) {
				i++
			}
			emit(src[start:i], numCol, false)
			continue
		}

		// Identifier, keyword, or function call.
		if isIdentStart(ch) {
			start := i
			i++
			for i < n && isIdentPart(src[i]) {
				i++
			}
			word := src[start:i]
			if _, isKW := syntaxKeywords[word]; isKW {
				emit(word, kwCol, false)
				continue
			}
			j := i
			for j < n && src[j] == ' ' {
				j++
			}
			if j < n && src[j] == '(' {
				emit(word, fnCol, false)
				continue
			}
			emit(word, defaultCol, false)
			continue
		}

		// Plain run until next token candidate.
		start := i
		i++
		for i < n && !isTokenStart(src, i) {
			i++
		}
		emit(src[start:i], defaultCol, false)
	}
	return out
}

func isTokenStart(src string, i int) bool {
	ch := src[i]
	if ch == '\'' || ch == '"' || ch == '`' || isIdentStart(ch) || (ch >= '0' && ch <= '9') {
		return true
	}
	if ch == '/' && i+1 < len(src) && src[i+1] == '/' {
		return true
	}
	if ch == '#' && (i == 0 || src[i-1] == ' ' || src[i-1] == '\t') {
		return true
	}
	return false
}

func isIdentStart(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9')
}

func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
