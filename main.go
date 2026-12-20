// MarkText is a cross-platform Markdown editor rendered natively on the GPU
// via MyGo (github.com/egoist/mygo/ui), defaulting to Simplified Chinese.
package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/marktext/marktext/internal/app"
	"github.com/marktext/marktext/internal/config"
	"github.com/marktext/marktext/internal/i18n"
)

func main() {
	mygo.App.SetName("MarkText")
	mygo.App.SetVersion("0.25.0")
	mygo.App.SetLanguages("zh-Hans", "en")
	mygo.App.SetOpenFileExtensions("md", "markdown", "mdown", "mkdn", "mkd", "txt")

	gotLock := mygo.App.RequestSingleInstanceLock()
	if !gotLock {
		return
	}

	cfgPath, cfgErr := config.DefaultPath()
	var prefs config.Preferences
	if cfgErr == nil {
		loaded, loadErr := config.Load(cfgPath)
		if loadErr == nil {
			prefs = loaded
		} else {
			prefs = config.Default()
		}
	} else {
		prefs = config.Default()
	}

	i18n.SetLocale(prefs.Language)
	if i18n.CurrentLocale() == i18n.LocaleEn {
		mygo.App.SetLocale("en")
	} else {
		mygo.App.SetLocale("zh-Hans")
	}

	editorApp := app.New(cfgPath, prefs)
	editorApp.OpenStartupPaths(os.Args[1:])

	mygo.App.OnOpenFile(func(path string) {
		if editorApp.Win != nil {
			editorApp.Win.Update(func() {
				_, _ = editorApp.OpenFilePath(path)
				editorApp.Win.Focus()
			})
			return
		}
		_, _ = editorApp.OpenFilePath(path)
	})

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		resolved := resolveArgsAgainstDir(args, workingDir)
		if editorApp.Win != nil {
			editorApp.Win.Update(func() {
				editorApp.OpenStartupPaths(resolved)
				editorApp.Win.Focus()
			})
		}
	})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     i18n.T().AppName,
			Width:     editorApp.Prefs.WindowWidth,
			Height:    editorApp.Prefs.WindowHeight,
			MinWidth:  720,
			MinHeight: 480,
			StateKey:  "main",
			Content:   ui.View(editorApp.View),
		})
		editorApp.BindWindow(win)
	})

	runErr := mygo.App.Run()
	if runErr != nil {
		log.Fatal(runErr)
	}
}

func resolveArgsAgainstDir(args []string, workingDir string) []string {
	if len(args) <= 1 {
		return nil
	}
	out := make([]string, 0, len(args)-1)
	for _, arg := range args[1:] {
		trimmed := strings.TrimSpace(arg)
		if trimmed == "" || strings.HasPrefix(trimmed, "-") {
			continue
		}
		if !filepath.IsAbs(trimmed) && workingDir != "" {
			trimmed = filepath.Join(workingDir, trimmed)
		}
		out = append(out, trimmed)
	}
	return out
}
