package document

import (
	"os"
	"path/filepath"
	"strings"
)

// Manager owns the ordered list of open tabs and tracks the active tab index.
// When all tabs are closed, Tabs is empty and ActiveIndex is -1.
type Manager struct {
	Tabs        []*Tab
	ActiveIndex int
	DefaultEOL  string
	nextID      int
}

// NewManager creates a Manager pre-populated with a single empty untitled tab.
func NewManager(defaultEOL string) *Manager {
	m := &Manager{
		ActiveIndex: -1,
		DefaultEOL:  defaultEOL,
	}
	m.NewUntitled("")
	return m
}

// Active returns the currently selected tab, or nil when no tabs are open.
func (m *Manager) Active() *Tab {
	if len(m.Tabs) == 0 {
		m.ActiveIndex = -1
		return nil
	}
	m.ActiveIndex = max(0, min(m.ActiveIndex, len(m.Tabs)-1))
	return m.Tabs[m.ActiveIndex]
}

// NewUntitled appends and activates a new untitled tab using the lowest unused
// 1-based untitled number so closing tabs never causes indices to climb forever.
func (m *Manager) NewUntitled(initialContent string) *Tab {
	m.nextID++
	untitledNum := m.lowestUnusedUntitledIndex()
	tab := NewTab(m.nextID, "", untitledNum, initialContent, m.DefaultEOL)
	if initialContent != "" {
		tab.richDirty = true
	}
	m.Tabs = append(m.Tabs, tab)
	m.ActiveIndex = len(m.Tabs) - 1
	return tab
}

func (m *Manager) lowestUnusedUntitledIndex() int {
	used := make(map[int]bool, len(m.Tabs))
	for _, tab := range m.Tabs {
		if tab.FilePath == "" && tab.UntitledIndex > 0 {
			used[tab.UntitledIndex] = true
		}
	}
	for n := 1; ; n++ {
		if !used[n] {
			return n
		}
	}
}

// OpenFile loads path into a tab, or activates an existing tab already pointing
// to path. If the only open tab is an untouched empty untitled tab, OpenFile
// replaces it instead of leaving a blank tab behind.
func (m *Manager) OpenFile(path string) (*Tab, error) {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	idx := m.FindByPath(cleaned)
	if idx >= 0 {
		m.ActiveIndex = idx
		return m.Tabs[idx], nil
	}

	raw, err := os.ReadFile(cleaned)
	if err != nil {
		return nil, err
	}

	m.nextID++
	tab := NewTab(m.nextID, cleaned, 0, string(raw), m.DefaultEOL)

	if len(m.Tabs) == 1 && m.Tabs[0].FilePath == "" && !m.Tabs[0].Modified() && m.Tabs[0].Markdown() == "" {
		m.Tabs[0] = tab
		m.ActiveIndex = 0
		return tab, nil
	}

	m.Tabs = append(m.Tabs, tab)
	m.ActiveIndex = len(m.Tabs) - 1
	return tab, nil
}

// FindByPath returns the tab index matching path (case-insensitively on Windows
// via filepath.Clean comparison), or -1 if not open.
func (m *Manager) FindByPath(path string) int {
	target := filepath.Clean(path)
	for i, tab := range m.Tabs {
		if tab.FilePath != "" && samePath(tab.FilePath, target) {
			return i
		}
	}
	return -1
}

// CloseAt removes the tab at idx without prompting. Closing the last remaining
// tab leaves Tabs empty (ActiveIndex = -1) instead of spawning a new untitled tab.
func (m *Manager) CloseAt(idx int) {
	if idx < 0 || idx >= len(m.Tabs) {
		return
	}
	m.Tabs = append(m.Tabs[:idx], m.Tabs[idx+1:]...)
	if len(m.Tabs) == 0 {
		m.ActiveIndex = -1
		return
	}
	if m.ActiveIndex >= len(m.Tabs) {
		m.ActiveIndex = len(m.Tabs) - 1
	} else if idx < m.ActiveIndex {
		m.ActiveIndex--
	}
}

// CloseOthers closes every non-modified tab except keepIdx.
func (m *Manager) CloseOthers(keepIdx int) {
	if keepIdx < 0 || keepIdx >= len(m.Tabs) {
		return
	}
	kept := m.Tabs[keepIdx]
	next := make([]*Tab, 0, len(m.Tabs))
	for i, tab := range m.Tabs {
		if i == keepIdx || tab.Modified() {
			next = append(next, tab)
		}
	}
	m.Tabs = next
	for i, tab := range m.Tabs {
		if tab == kept {
			m.ActiveIndex = i
			return
		}
	}
	if len(m.Tabs) == 0 {
		m.ActiveIndex = -1
		return
	}
	m.ActiveIndex = 0
}

// CloseSaved closes all tabs that have no unsaved modifications. When every tab
// was saved, Tabs becomes empty.
func (m *Manager) CloseSaved() {
	var active *Tab
	if m.ActiveIndex >= 0 && m.ActiveIndex < len(m.Tabs) {
		active = m.Tabs[m.ActiveIndex]
	}
	next := make([]*Tab, 0, len(m.Tabs))
	for _, tab := range m.Tabs {
		if tab.Modified() {
			next = append(next, tab)
		}
	}
	m.Tabs = next
	if len(m.Tabs) == 0 {
		m.ActiveIndex = -1
		return
	}
	for i, tab := range m.Tabs {
		if tab == active {
			m.ActiveIndex = i
			return
		}
	}
	m.ActiveIndex = 0
}

// HasModified reports whether any open tab has unsaved changes.
func (m *Manager) HasModified() bool {
	for _, tab := range m.Tabs {
		if tab.Modified() {
			return true
		}
	}
	return false
}

// OpenFilePaths returns the disk paths of all backed tabs in tab order for
// session restoration.
func (m *Manager) OpenFilePaths() []string {
	out := make([]string, 0, len(m.Tabs))
	for _, tab := range m.Tabs {
		if tab.FilePath != "" {
			out = append(out, tab.FilePath)
		}
	}
	return out
}

// ToggleTaskLine flips a GFM task checkbox (- [ ] <-> - [x]) on 1-based lineNum
// inside tab's source buffer.
func ToggleTaskLine(tab *Tab, lineNum int, checked bool) {
	if tab == nil || lineNum < 1 {
		return
	}
	tab.SyncToSource()
	src := tab.Source.Buffer.String()
	lines := strings.Split(src, "\n")
	idx := lineNum - 1
	if idx >= len(lines) {
		return
	}
	line := lines[idx]
	var updated string
	if checked {
		pos := strings.Index(line, "[ ]")
		if pos >= 0 {
			updated = line[:pos] + "[x]" + line[pos+3:]
		}
	} else {
		posLower := strings.Index(line, "[x]")
		posUpper := strings.Index(line, "[X]")
		if posLower >= 0 {
			updated = line[:posLower] + "[ ]" + line[posLower+3:]
		} else if posUpper >= 0 {
			updated = line[:posUpper] + "[ ]" + line[posUpper+3:]
		}
	}
	if updated == "" || updated == line {
		return
	}
	lines[idx] = updated
	tab.Source.Buffer.Set(strings.Join(lines, "\n"))
	tab.lastBufVersion = tab.Source.Buffer.String()
	tab.richFromSource = true
}

func samePath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if os.PathSeparator == '\\' {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}
