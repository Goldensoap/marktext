package markdown

import "strings"

// Heading represents one entry in a Markdown document's outline (Table of Contents).
type Heading struct {
	Level      int    // 1 through 6.
	Text       string // Display title stripped of surrounding ATX hashes and inline emphasis markers.
	Line       int    // 1-based line number in the source document.
	ByteOffset int    // Byte offset of the heading line start.
}

// ExtractOutline parses ATX (#..######) and Setext (=== / ---) headings while
// skipping YAML front matter and fenced code blocks (``` or ~~~).
func ExtractOutline(src string) []Heading {
	if src == "" {
		return nil
	}

	var headings []Heading
	lines := strings.Split(src, "\n")

	var (
		offset       int
		inFence      bool
		fenceChar    byte
		fenceLen     int
		inFrontMat   bool
		prevText     string
		prevLineNum  int
		prevLineOff  int
		prevEligible bool
	)

	for idx, rawLine := range lines {
		lineNum := idx + 1
		lineOff := offset
		offset += len(rawLine) + 1

		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)

		if idx == 0 && trimmed == "---" {
			inFrontMat = true
			prevEligible = false
			continue
		}
		if inFrontMat {
			if trimmed == "---" || trimmed == "..." {
				inFrontMat = false
			}
			prevEligible = false
			continue
		}

		if ch, n, ok := parseFenceMarker(line); ok {
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = n
				prevEligible = false
				continue
			}
			if ch == fenceChar && n >= fenceLen && strings.TrimSpace(strings.TrimLeft(trimmed, string(ch))) == "" {
				inFence = false
				prevEligible = false
				continue
			}
		}
		if inFence {
			prevEligible = false
			continue
		}

		if level, title, ok := parseATXHeading(line); ok {
			headings = append(headings, Heading{
				Level:      level,
				Text:       cleanHeadingText(title),
				Line:       lineNum,
				ByteOffset: lineOff,
			})
			prevEligible = false
			continue
		}

		if prevEligible {
			if level, ok := parseSetextUnderline(line); ok {
				headings = append(headings, Heading{
					Level:      level,
					Text:       cleanHeadingText(prevText),
					Line:       prevLineNum,
					ByteOffset: prevLineOff,
				})
				prevEligible = false
				continue
			}
		}

		if trimmed != "" && !strings.HasPrefix(trimmed, ">") && !strings.HasPrefix(trimmed, "- ") && !strings.HasPrefix(trimmed, "* ") {
			prevText = trimmed
			prevLineNum = lineNum
			prevLineOff = lineOff
			prevEligible = true
		} else {
			prevEligible = false
		}
	}

	return headings
}

func parseFenceMarker(line string) (ch byte, count int, ok bool) {
	s := trimUpToThreeSpaces(line)
	if len(s) < 3 {
		return 0, 0, false
	}
	first := s[0]
	if first != '`' && first != '~' {
		return 0, 0, false
	}
	n := 0
	for n < len(s) && s[n] == first {
		n++
	}
	if n < 3 {
		return 0, 0, false
	}
	return first, n, true
}

func parseATXHeading(line string) (level int, title string, ok bool) {
	s := trimUpToThreeSpaces(line)
	if s == "" || s[0] != '#' {
		return 0, "", false
	}
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n > 6 {
		return 0, "", false
	}
	rest := s[n:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	rest = strings.TrimSpace(rest)
	// Strip optional closing ATX hashes when preceded by whitespace.
	if trimmedHashes := strings.TrimRight(rest, "#"); len(trimmedHashes) < len(rest) {
		if trimmedHashes == "" || strings.HasSuffix(trimmedHashes, " ") || strings.HasSuffix(trimmedHashes, "\t") {
			rest = strings.TrimSpace(trimmedHashes)
		}
	}
	if rest == "" {
		rest = "(无标题)"
	}
	return n, rest, true
}

func parseSetextUnderline(line string) (level int, ok bool) {
	s := strings.TrimSpace(trimUpToThreeSpaces(line))
	if len(s) < 2 {
		return 0, false
	}
	ch := s[0]
	if ch != '=' && ch != '-' {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ch {
			return 0, false
		}
	}
	if ch == '=' {
		return 1, true
	}
	return 2, true
}

func trimUpToThreeSpaces(s string) string {
	spaces := 0
	for spaces < 3 && spaces < len(s) && s[spaces] == ' ' {
		spaces++
	}
	return s[spaces:]
}

func cleanHeadingText(s string) string {
	// Strip simple inline code/emphasis markers for compact TOC display.
	replacer := strings.NewReplacer(
		"**", "",
		"__", "",
		"~~", "",
		"==", "",
		"`", "",
	)
	cleaned := strings.TrimSpace(replacer.Replace(s))
	if cleaned == "" {
		return s
	}
	return cleaned
}
