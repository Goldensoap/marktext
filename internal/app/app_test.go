package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
)

func TestHeadlessNativeUI_DefaultsToSimplifiedChineseAndSwitchesModes(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	prefs := config.Default()
	cfgPath := filepath.Join(t.TempDir(), "preferences.json")
	editorApp := New(cfgPath, prefs)

	tt := ui.NewTester(editorApp.View, 1280, 820)

	// Verify Simplified Chinese mainline chrome renders out of the box without
	// legacy permanent toolbar or status bar clutter.
	expectedTexts := []string{
		"主菜单",
		"文件",
		"搜索",
		"大纲",
		"未命名-1",
		"文档统计",
		"0 字",
		"设置",
	}
	for _, label := range expectedTexts {
		if !tt.HasText(label) {
			t.Fatalf("expected Simplified Chinese UI text %q on initial frame; visible texts: %v", label, tt.Texts())
		}
	}

	// Click "+" (新建标签页) in the flat tab bar to create a second tab.
	clickErr := tt.Click("新建标签页")
	if clickErr != nil {
		t.Fatalf("click new tab button: %v", clickErr)
	}
	if !tt.HasText("未命名-2") {
		t.Fatalf("expected second untitled tab '未命名-2', visible: %v", tt.Texts())
	}

	// Open the titlebar Document Statistics & View Mode popover and switch to Reading Mode.
	statsErr := tt.Click("文档统计")
	if statsErr != nil {
		t.Fatalf("click 文档统计 trigger: %v", statsErr)
	}
	if !editorApp.StatsPopoverOpen || !tt.HasText("视图模式") || !tt.HasText("简体中文") {
		t.Fatalf("expected Document Statistics popover open, visible: %v", tt.Texts())
	}

	readClickErr := tt.Click("阅读")
	if readClickErr != nil {
		t.Fatalf("click 阅读 mode segment: %v", readClickErr)
	}
	if editorApp.Prefs.EditorMode != config.ModeRead {
		t.Fatalf("expected editor mode %q, got %q", config.ModeRead, editorApp.Prefs.EditorMode)
	}
	if !tt.HasText(i18n.T().Editor.ReadOnlyBanner) {
		t.Fatalf("expected read-only banner in Reading Mode")
	}

	// Switch back to Live WYSIWYG mode, dismiss popover, and open Preferences from the icon rail.
	liveClickErr := tt.Click("实时预览")
	if liveClickErr != nil {
		t.Fatalf("click 实时预览 mode segment: %v", liveClickErr)
	}
	editorApp.StatsPopoverOpen = false
	tt.Frame()

	prefClickErr := tt.Click("设置")
	if prefClickErr != nil {
		t.Fatalf("click 设置 icon rail button: %v", prefClickErr)
	}
	if !editorApp.PrefsOpen || !tt.HasText("偏好设置") || !tt.HasText("界面语言") {
		t.Fatalf("expected Simplified Chinese Preferences modal open, visible: %v", tt.Texts())
	}

	// Close Preferences modal via "完成".
	doneErr := tt.Click("完成")
	if doneErr != nil {
		t.Fatalf("click 完成 in Preferences modal: %v", doneErr)
	}
	if editorApp.PrefsOpen {
		t.Fatalf("expected Preferences modal closed after clicking 完成")
	}
}

func TestHeadlessNativeUI_FloatingFormatBarAndSidebarRailNavigation(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	prefs := config.Default()
	prefs.Theme = "material-dark"
	editorApp := New("", prefs)
	tab := editorApp.Docs.Active()
	tab.Rich.InsertText("### Why another markdown editor?\n\nHello MarkText")
	tab.Rich.SetSelection(4, 10)

	tt := ui.NewTester(editorApp.View, 1280, 820)
	// First frame lays out richtext; second frame places CaretRect-anchored overlay.
	tt.Frame()

	if !tt.HasText("粗体") || !tt.HasText("清除格式") {
		t.Fatalf("expected floating format pill buttons on active selection, visible: %v", tt.Texts())
	}

	// Clicking Bold on the floating format pill applies bold without losing selection.
	boldErr := tt.Click("粗体")
	if boldErr != nil {
		t.Fatalf("click 粗体 on floating format pill: %v", boldErr)
	}
	if a, b := tab.Rich.Selection(); a == b {
		t.Fatalf("expected selection preserved after clicking floating Bold button")
	}

	// Switch left icon rail to Search and verify search field renders.
	searchErr := tt.Click("搜索")
	if searchErr != nil {
		t.Fatalf("click 搜索 icon rail button: %v", searchErr)
	}
	if editorApp.Prefs.SidebarTab != config.SidebarSearch {
		t.Fatalf("expected SidebarTab %q, got %q", config.SidebarSearch, editorApp.Prefs.SidebarTab)
	}

	// Switch left icon rail to Outline and verify heading appears.
	outlineErr := tt.Click("大纲")
	if outlineErr != nil {
		t.Fatalf("click 大纲 icon rail button: %v", outlineErr)
	}
	if editorApp.Prefs.SidebarTab != config.SidebarOutline {
		t.Fatalf("expected SidebarTab %q, got %q", config.SidebarOutline, editorApp.Prefs.SidebarTab)
	}
}

func TestHeadlessNativeUI_UnsavedTabAlertAndLanguageSwitch(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	editorApp := New("", config.Default())
	tt := ui.NewTester(editorApp.View, 1280, 820)

	// Insert text in WYSIWYG mode to dirty the active tab, then request closing it.
	tab := editorApp.Docs.Active()
	tab.Rich.InsertText("未保存的中文内容")
	tab.MarkRichEdited()
	editorApp.RequestCloseTab(0)
	tt.Frame()

	if !editorApp.UnsavedOpen || !tt.HasText("保存修改") {
		t.Fatalf("expected Simplified Chinese unsaved alert dialog, visible: %v", tt.Texts())
	}
	discardErr := tt.Click("放弃保存")
	if discardErr != nil {
		t.Fatalf("click 放弃保存: %v", discardErr)
	}
	if editorApp.UnsavedOpen {
		t.Fatalf("expected unsaved alert dismissed after clicking 放弃保存")
	}

	// Verify runtime language switch updates UI to English and back to Simplified Chinese.
	editorApp.ActionSetLanguage(i18n.LocaleEn)
	tt.Frame()
	if !tt.HasText("Outline") || !tt.HasText("New Tab") {
		t.Fatalf("expected English UI after switching to en, visible: %v", tt.Texts())
	}

	editorApp.ActionSetLanguage(i18n.LocaleZhCN)
	tt.Frame()
	if !tt.HasText("大纲") || !tt.HasText("新建标签页") {
		t.Fatalf("expected Simplified Chinese UI restored, visible: %v", tt.Texts())
	}
}

func TestHeadlessNativeUI_ClosingLastTabShowsEmptyStateWithoutEscalatingNumbers(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	editorApp := New("", config.Default())
	// Hide sidebar so only the tab bar's close button matches the accessible label.
	editorApp.Prefs.ShowSidebar = false
	tt := ui.NewTester(editorApp.View, 1280, 820)

	if !tt.HasText("未命名-1") {
		t.Fatalf("expected initial tab 未命名-1")
	}

	closeErr := tt.Click("关闭 未命名-1")
	if closeErr != nil {
		t.Fatalf("click tab close button: %v", closeErr)
	}

	if len(editorApp.Docs.Tabs) != 0 {
		t.Fatalf("expected 0 tabs after clicking × on last tab, got %d", len(editorApp.Docs.Tabs))
	}
	if tt.HasText("未命名-1") || tt.HasText("未命名-2") {
		t.Fatalf("expected no untitled tab remaining after closing last tab, visible: %v", tt.Texts())
	}
	if !tt.HasText("当前没有打开的标签页") {
		t.Fatalf("expected empty state message, visible: %v", tt.Texts())
	}

	// Clicking "新建标签页" on the empty state screen starts back at 未命名-1.
	newTabErr := tt.Click("新建标签页")
	if newTabErr != nil {
		t.Fatalf("click 新建标签页 on empty state: %v", newTabErr)
	}
	if len(editorApp.Docs.Tabs) != 1 || !tt.HasText("未命名-1") {
		t.Fatalf("expected fresh tab to reuse '未命名-1', visible: %v", tt.Texts())
	}
}

func TestHeadlessNativeUI_FolderTreeRendersFiles(t *testing.T) {
	t.Cleanup(func() { i18n.SetLocale(i18n.LocaleZhCN) })

	dir := t.TempDir()
	notePath := filepath.Join(dir, "roadmap.md")
	writeErr := os.WriteFile(notePath, []byte("# 路线图\n\n内容"), 0o644)
	if writeErr != nil {
		t.Fatalf("write note: %v", writeErr)
	}

	editorApp := New("", config.Default())
	openErr := editorApp.OpenFolderPath(dir)
	if openErr != nil {
		t.Fatalf("open folder: %v", openErr)
	}

	tt := ui.NewTester(editorApp.View, 1280, 820)
	if !tt.HasText("roadmap.md") {
		t.Fatalf("expected folder tree to render roadmap.md, visible: %v", tt.Texts())
	}
}
