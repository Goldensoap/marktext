// Package workspace provides project folder tree loading, file operations, and
// multi-file text search for MarkText's sidebar.
package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Node represents a file or directory inside an opened workspace folder.
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Open     bool
	Children []*Node
}

var defaultIgnoredDirs = map[string]struct{}{
	".git":         {},
	".hg":          {},
	".svn":         {},
	"node_modules": {},
	".idea":        {},
	".vscode":      {},
}

// IsMarkdownFile reports whether path has a common Markdown or plain-text note
// extension.
func IsMarkdownFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkdn", ".mkd", ".mdx", ".txt":
		return true
	default:
		return false
	}
}

// LoadTree scans rootDir into a hierarchical Node tree, placing directories
// before files in case-insensitive alphabetical order. Hidden dotfiles and VCS
// folders are skipped; openPaths preserves expanded folder states across
// refreshes.
func LoadTree(rootDir string, openPaths map[string]bool) (*Node, error) {
	cleanRoot := filepath.Clean(rootDir)
	info, err := os.Stat(cleanRoot)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("workspace path is not a directory")
	}

	root := &Node{
		Name:  filepath.Base(cleanRoot),
		Path:  cleanRoot,
		IsDir: true,
		Open:  true,
	}
	children, err := readChildren(cleanRoot, openPaths, 0)
	if err != nil {
		return nil, err
	}
	root.Children = children
	return root, nil
}

const maxTreeDepth = 12

func readChildren(dir string, openPaths map[string]bool, depth int) ([]*Node, error) {
	if depth >= maxTreeDepth {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	nodes := make([]*Node, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if entry.IsDir() {
			if _, skip := defaultIgnoredDirs[name]; skip {
				continue
			}
			childPath := filepath.Join(dir, name)
			isOpen := openPaths[childPath]
			sub, subErr := readChildren(childPath, openPaths, depth+1)
			if subErr != nil {
				sub = nil
			}
			nodes = append(nodes, &Node{
				Name:     name,
				Path:     childPath,
				IsDir:    true,
				Open:     isOpen,
				Children: sub,
			})
			continue
		}
		if !IsMarkdownFile(name) {
			continue
		}
		nodes = append(nodes, &Node{
			Name:  name,
			Path:  filepath.Join(dir, name),
			IsDir: false,
		})
	}

	slices.SortFunc(nodes, func(a, b *Node) int {
		if a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return nodes, nil
}

// CollectOpenDirs records every expanded directory path in root so refreshes
// keep the user's open folders intact.
func CollectOpenDirs(root *Node) map[string]bool {
	out := make(map[string]bool)
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil || !n.IsDir {
			return
		}
		if n.Open {
			out[n.Path] = true
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(root)
	return out
}

// CreateMarkdownFile creates an empty UTF-8 Markdown file under dir, appending
// ".md" when name has no extension. It refuses to overwrite existing files.
func CreateMarkdownFile(dir, name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errors.New("file name cannot be empty")
	}
	if strings.ContainsAny(trimmed, `/\`) {
		return "", errors.New("file name cannot contain path separators")
	}
	if filepath.Ext(trimmed) == "" {
		trimmed += ".md"
	}
	target := filepath.Join(dir, trimmed)
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	closeErr := f.Close()
	if closeErr != nil {
		return "", closeErr
	}
	return target, nil
}

// CreateSubfolder creates a new directory named name inside parentDir.
func CreateSubfolder(parentDir, name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errors.New("folder name cannot be empty")
	}
	if strings.ContainsAny(trimmed, `/\`) {
		return "", errors.New("folder name cannot contain path separators")
	}
	target := filepath.Join(parentDir, trimmed)
	_, statErr := os.Stat(target)
	if statErr == nil {
		return "", os.ErrExist
	}
	mkdirErr := os.MkdirAll(target, 0o755)
	if mkdirErr != nil {
		return "", mkdirErr
	}
	return target, nil
}
