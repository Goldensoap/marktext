package app

import (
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

	// Verify Simplified Chinese chrome renders out of the box.
	expectedTexts := []string{
		"文件",
		"大纲",
		"搜索",
		"未命名-1",
		"实时预览",
		"分屏",
		"源码",
		"阅读",
		"简体中文",
		"设置",
	}
	for _, label := range expectedTexts {
		if !tt.HasText(label) {
			t.Fatalf("expected Simplified Chinese UI text %q on initial frame; visible texts: %v", label, tt.Texts())
		}
	}

	// Click "+" to create a second tab and confirm "未命名-2" appears.
	clickErr := tt.Click("+")
	if clickErr != nil {
		t.Fatalf("click new tab button: %v", clickErr)
	}
	if !tt.HasText("未命名-2") {
		t.Fatalf("expected second untitled tab '未命名-2', visible: %v", tt.Texts())
	}

	// Switch to Reading Mode via the segmented mode switcher.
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

	// Switch back to Live WYSIWYG mode and open Preferences modal.
	liveClickErr := tt.Click("实时预览")
	if liveClickErr != nil {
		t.Fatalf("click 实时预览 mode segment: %v", liveClickErr)
	}
	prefClickErr := tt.Click("设置")
	if prefClickErr != nil {
		t.Fatalf("click 设置 button: %v", prefClickErr)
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
	if !tt.HasText("Outline") || !tt.HasText("English") {
		t.Fatalf("expected English UI after switching to en, visible: %v", tt.Texts())
	}

	editorApp.ActionSetLanguage(i18n.LocaleZhCN)
	tt.Frame()
	if !tt.HasText("大纲") || !tt.HasText("简体中文") {
		t.Fatalf("expected Simplified Chinese UI restored, visible: %v", tt.Texts())
	}
}
