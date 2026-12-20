package markdown

import (
	"fmt"
	"html"
	"strings"
)

// ExportHTML renders a Markdown document into a standalone, responsive UTF-8
// HTML5 page styled after MarkText's default export theme.
func ExportHTML(title, src string, dark bool) string {
	if strings.TrimSpace(title) == "" {
		title = "MarkText 文档"
	}
	bg, fg, muted, border, codeBg, quoteBg, accent := "#ffffff", "#24292f", "#57606a", "#d0d7de", "#f6f8fa", "#f8fafc", "#33b579"
	if dark {
		bg, fg, muted, border, codeBg, quoteBg, accent = "#1e222a", "#dcdfe4", "#8b949e", "#363b44", "#282c34", "#242830", "#409eff"
	}

	body := renderBodyHTML(src)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
  <style>
    :root {
      color-scheme: %s;
    }
    body {
      margin: 0;
      padding: 48px 24px;
      background: %s;
      color: %s;
      font-family: -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", "Noto Sans CJK SC", sans-serif;
      font-size: 16px;
      line-height: 1.72;
    }
    article {
      max-width: 820px;
      margin: 0 auto;
    }
    h1, h2, h3, h4, h5, h6 {
      margin-top: 1.5em;
      margin-bottom: 0.6em;
      line-height: 1.3;
      font-weight: 600;
    }
    h1, h2 {
      padding-bottom: 0.3em;
      border-bottom: 1px solid %s;
    }
    a { color: %s; text-decoration: none; }
    a:hover { text-decoration: underline; }
    code {
      font-family: "JetBrains Mono", "Cascadia Code", Consolas, monospace;
      font-size: 0.9em;
      padding: 0.18em 0.4em;
      border-radius: 4px;
      background: %s;
    }
    pre {
      padding: 16px;
      overflow-x: auto;
      border-radius: 8px;
      background: %s;
      border: 1px solid %s;
    }
    pre code {
      padding: 0;
      background: transparent;
    }
    blockquote {
      margin: 1em 0;
      padding: 0.4em 1em;
      border-left: 4px solid %s;
      background: %s;
      color: %s;
    }
    table {
      width: 100%%;
      border-collapse: collapse;
      margin: 1.2em 0;
    }
    th, td {
      border: 1px solid %s;
      padding: 8px 12px;
      text-align: left;
    }
    th {
      background: %s;
      font-weight: 600;
    }
    hr {
      border: 0;
      border-top: 1px solid %s;
      margin: 2em 0;
    }
    mark {
      padding: 0.1em 0.3em;
      border-radius: 3px;
    }
    li.task-item {
      list-style: none;
      margin-left: -1.4em;
    }
    li.task-item input {
      margin-right: 0.5em;
    }
    img {
      max-width: 100%%;
      border-radius: 6px;
    }
  </style>
</head>
<body>
  <article>
%s  </article>
</body>
</html>
`, html.EscapeString(title), ternary(dark, "dark", "light"), bg, fg, border, accent, codeBg, codeBg, border, accent, quoteBg, muted, border, codeBg, border, body)
}

func renderBodyHTML(src string) string {
	normalized := strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var out strings.Builder
	i := 0
	// Skip optional YAML front matter.
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for j := 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "---" || t == "..." {
				i = j + 1
				break
			}
		}
	}

	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			i++
			continue
		}

		// Fenced code blocks.
		if ch, count, ok := parseFenceMarker(line); ok {
			info := strings.TrimSpace(strings.TrimLeft(trimmed, string(ch)))
			i++
			var code strings.Builder
			for i < len(lines) {
				if c2, n2, ok2 := parseFenceMarker(lines[i]); ok2 && c2 == ch && n2 >= count &&
					strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(lines[i]), string(ch))) == "" {
					i++
					break
				}
				code.WriteString(lines[i])
				code.WriteByte('\n')
				i++
			}
			if info != "" {
				fmt.Fprintf(&out, "    <pre><code class=\"language-%s\">%s</code></pre>\n",
					html.EscapeString(info), html.EscapeString(code.String()))
			} else {
				fmt.Fprintf(&out, "    <pre><code>%s</code></pre>\n", html.EscapeString(code.String()))
			}
			continue
		}

		// ATX headings.
		if level, headingText, ok := parseATXHeading(line); ok {
			fmt.Fprintf(&out, "    <h%d>%s</h%d>\n", level, renderInlineHTML(headingText), level)
			i++
			continue
		}

		// Horizontal rule.
		if isThematicBreak(trimmed) {
			out.WriteString("    <hr>\n")
			i++
			continue
		}

		// GFM pipe tables.
		if i+1 < len(lines) && strings.Contains(line, "|") && isTableDelimiterLine(lines[i+1]) {
			headers := splitTableCells(line)
			i += 2
			out.WriteString("    <table>\n      <thead>\n        <tr>")
			for _, h := range headers {
				fmt.Fprintf(&out, "<th>%s</th>", renderInlineHTML(h))
			}
			out.WriteString("</tr>\n      </thead>\n      <tbody>\n")
			for i < len(lines) && strings.TrimSpace(lines[i]) != "" && strings.Contains(lines[i], "|") {
				cells := splitTableCells(lines[i])
				out.WriteString("        <tr>")
				for col := range len(headers) {
					val := ""
					if col < len(cells) {
						val = cells[col]
					}
					fmt.Fprintf(&out, "<td>%s</td>", renderInlineHTML(val))
				}
				out.WriteString("</tr>\n")
				i++
			}
			out.WriteString("      </tbody>\n    </table>\n")
			continue
		}

		// Blockquotes.
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				q := strings.TrimSpace(lines[i])
				q = strings.TrimPrefix(q, ">")
				q = strings.TrimPrefix(q, " ")
				qLines = append(qLines, q)
				i++
			}
			fmt.Fprintf(&out, "    <blockquote>\n%s    </blockquote>\n", renderBodyHTML(strings.Join(qLines, "\n")))
			continue
		}

		// Unordered / Task lists.
		if isBulletItem(trimmed) {
			out.WriteString("    <ul>\n")
			for i < len(lines) && isBulletItem(strings.TrimSpace(lines[i])) {
				item := stripBulletMarker(strings.TrimSpace(lines[i]))
				switch {
				case strings.HasPrefix(item, "[x] ") || strings.HasPrefix(item, "[X] "):
					fmt.Fprintf(&out, "      <li class=\"task-item\"><input type=\"checkbox\" checked disabled>%s</li>\n",
						renderInlineHTML(item[4:]))
				case strings.HasPrefix(item, "[ ] "):
					fmt.Fprintf(&out, "      <li class=\"task-item\"><input type=\"checkbox\" disabled>%s</li>\n",
						renderInlineHTML(item[4:]))
				default:
					fmt.Fprintf(&out, "      <li>%s</li>\n", renderInlineHTML(item))
				}
				i++
			}
			out.WriteString("    </ul>\n")
			continue
		}

		// Ordered lists.
		if _, ok := stripOrderedPrefix(trimmed); ok {
			out.WriteString("    <ol>\n")
			for i < len(lines) {
				item, okItem := stripOrderedPrefix(strings.TrimSpace(lines[i]))
				if !okItem {
					break
				}
				fmt.Fprintf(&out, "      <li>%s</li>\n", renderInlineHTML(item))
				i++
			}
			out.WriteString("    </ol>\n")
			continue
		}

		// Standard paragraphs (including Setext check on second line).
		if i+1 < len(lines) {
			if level, ok := parseSetextUnderline(lines[i+1]); ok {
				fmt.Fprintf(&out, "    <h%d>%s</h%d>\n", level, renderInlineHTML(trimmed), level)
				i += 2
				continue
			}
		}

		var para []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ">") ||
				isBulletItem(t) || isThematicBreak(t) {
				break
			}
			_, _, isFence := parseFenceMarker(lines[i])
			if isFence {
				break
			}
			_, isOrdered := stripOrderedPrefix(t)
			if isOrdered {
				break
			}
			para = append(para, t)
			i++
		}
		fmt.Fprintf(&out, "    <p>%s</p>\n", renderInlineHTML(strings.Join(para, " ")))
	}

	return out.String()
}

func renderInlineHTML(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		// Inline code span.
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				b.WriteString("<code>")
				b.WriteString(html.EscapeString(s[i+1 : i+1+end]))
				b.WriteString("</code>")
				i += end + 2
				continue
			}
		}
		// Image ![alt](url).
		if strings.HasPrefix(s[i:], "![") {
			if alt, url, consumed, ok := parseBracketLink(s[i+1:]); ok {
				fmt.Fprintf(&b, `<img src="%s" alt="%s">`, html.EscapeString(url), html.EscapeString(alt))
				i += 1 + consumed
				continue
			}
		}
		// Hyperlink [text](url).
		if s[i] == '[' {
			if label, url, consumed, ok := parseBracketLink(s[i:]); ok {
				fmt.Fprintf(&b, `<a href="%s">%s</a>`, html.EscapeString(url), renderInlineHTML(label))
				i += consumed
				continue
			}
		}
		// Paired markers: **, ~~, ==, *.
		inner, consumed, matchedBold := matchPairedMarker(s[i:], "**")
		if matchedBold {
			writeHTMLTag(&b, "strong", renderInlineHTML(inner))
			i += consumed
			continue
		}
		inner, consumed, matchedDel := matchPairedMarker(s[i:], "~~")
		if matchedDel {
			writeHTMLTag(&b, "del", renderInlineHTML(inner))
			i += consumed
			continue
		}
		inner, consumed, matchedMark := matchPairedMarker(s[i:], "==")
		if matchedMark {
			writeHTMLTag(&b, "mark", renderInlineHTML(inner))
			i += consumed
			continue
		}
		inner, consumed, matchedEm := matchPairedMarker(s[i:], "*")
		if matchedEm {
			writeHTMLTag(&b, "em", renderInlineHTML(inner))
			i += consumed
			continue
		}

		// Escape single HTML-sensitive ASCII byte or copy UTF-8 byte directly.
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteByte(s[i])
		}
		i++
	}
	return b.String()
}

func matchPairedMarker(s, marker string) (inner string, consumed int, ok bool) {
	if !strings.HasPrefix(s, marker) {
		return "", 0, false
	}
	rest := s[len(marker):]
	end := strings.Index(rest, marker)
	if end <= 0 {
		return "", 0, false
	}
	return rest[:end], len(marker)*2 + end, true
}

func writeHTMLTag(b *strings.Builder, tag, content string) {
	b.WriteByte('<')
	b.WriteString(tag)
	b.WriteByte('>')
	b.WriteString(content)
	b.WriteString("</")
	b.WriteString(tag)
	b.WriteByte('>')
}

func parseBracketLink(s string) (label, url string, consumed int, ok bool) {
	if len(s) < 4 || s[0] != '[' {
		return "", "", 0, false
	}
	closeBracket := strings.IndexByte(s, ']')
	if closeBracket < 0 || closeBracket+1 >= len(s) || s[closeBracket+1] != '(' {
		return "", "", 0, false
	}
	closeParen := strings.IndexByte(s[closeBracket+2:], ')')
	if closeParen < 0 {
		return "", "", 0, false
	}
	label = s[1:closeBracket]
	url = strings.TrimSpace(s[closeBracket+2 : closeBracket+2+closeParen])
	consumed = closeBracket + 2 + closeParen + 1
	return label, url, consumed, true
}

func isThematicBreak(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == ch {
			count++
		} else if trimmed[i] != ' ' {
			return false
		}
	}
	return count >= 3
}

func isBulletItem(trimmed string) bool {
	return strings.HasPrefix(trimmed, "- ") ||
		strings.HasPrefix(trimmed, "* ") ||
		strings.HasPrefix(trimmed, "+ ")
}

func stripBulletMarker(trimmed string) string {
	if len(trimmed) >= 2 {
		return strings.TrimSpace(trimmed[2:])
	}
	return trimmed
}

func isTableDelimiterLine(line string) bool {
	cells := splitTableCells(line)
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		c := strings.TrimSpace(cell)
		c = strings.TrimPrefix(c, ":")
		c = strings.TrimSuffix(c, ":")
		if len(c) < 3 || strings.Trim(c, "-") != "" {
			return false
		}
	}
	return true
}

func splitTableCells(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
