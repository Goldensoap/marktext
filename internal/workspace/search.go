package workspace

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// SearchHit describes a single line match inside a workspace Markdown file.
type SearchHit struct {
	Path    string
	RelPath string
	Line    int // 1-based line number.
	Column  int // 1-based byte column of the first match on the line.
	Preview string
}

// SearchSummary aggregates workspace search results across all scanned files.
type SearchSummary struct {
	Hits         []SearchHit
	TotalMatches int
	MatchedFiles int
	Truncated    bool
}

const (
	maxSearchHits     = 300
	maxSearchFileSize = 4 * 1024 * 1024
)

// SearchFolder scans Markdown and plain-text files under rootDir for query.
// Results stop accumulating hits past maxSearchHits so large repositories stay
// responsive.
func SearchFolder(rootDir, query string, caseSensitive bool) (SearchSummary, error) {
	var summary SearchSummary
	q := strings.TrimSpace(query)
	if q == "" || strings.TrimSpace(rootDir) == "" {
		return summary, nil
	}

	needle := q
	if !caseSensitive {
		needle = strings.ToLower(q)
	}

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != rootDir && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if _, skip := defaultIgnoredDirs[name]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || !IsMarkdownFile(name) {
			return nil
		}
		info, statErr := d.Info()
		if statErr != nil || info.Size() > maxSearchFileSize {
			return nil
		}

		fileMatched := scanFileMatches(rootDir, path, needle, caseSensitive, &summary)
		if fileMatched {
			summary.MatchedFiles++
		}
		if summary.Truncated {
			return filepath.SkipAll
		}
		return nil
	})
	return summary, err
}

func scanFileMatches(rootDir, path, needle string, caseSensitive bool, summary *SearchSummary) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	rel, relErr := filepath.Rel(rootDir, path)
	if relErr != nil {
		rel = filepath.Base(path)
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)

	lineNum := 0
	matchedAny := false
	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		hay := raw
		if !caseSensitive {
			hay = strings.ToLower(raw)
		}
		idx := strings.Index(hay, needle)
		if idx < 0 {
			continue
		}

		matchedAny = true
		summary.TotalMatches += strings.Count(hay, needle)
		if len(summary.Hits) >= maxSearchHits {
			summary.Truncated = true
			return true
		}

		preview := strings.TrimSpace(raw)
		if len(preview) > 140 {
			preview = preview[:140] + "…"
		}
		summary.Hits = append(summary.Hits, SearchHit{
			Path:    path,
			RelPath: rel,
			Line:    lineNum,
			Column:  idx + 1,
			Preview: preview,
		})
	}
	return matchedAny
}
