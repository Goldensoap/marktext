// Package i18n provides localized UI strings for MarkText.
// Simplified Chinese (zh-CN) is the fallback and default locale whenever an
// empty or unknown locale tag is requested.
package i18n

import "sync/atomic"

const (
	LocaleZhCN = "zh-CN"
	LocaleEn   = "en"
)

// Option describes a selectable UI language in preferences.
type Option struct {
	Code  string
	Label string
}

// SupportedLocales returns all built-in UI languages in display order, with
// Simplified Chinese listed first to match the application default.
func SupportedLocales() []Option {
	return []Option{
		{Code: LocaleZhCN, Label: "简体中文"},
		{Code: LocaleEn, Label: "English"},
	}
}

// Catalog groups all user-facing strings by UI region so callers get
// compile-time field checks instead of untyped string lookups.
type Catalog struct {
	AppName string

	Menu struct {
		File              string
		NewTab            string
		OpenFile          string
		OpenFolder        string
		OpenRecent        string
		ClearRecent       string
		Save              string
		SaveAs            string
		SaveAll           string
		AutoSave          string
		ExportHTML        string
		Preferences       string
		CloseTab          string
		Quit              string
		Edit              string
		Undo              string
		Redo              string
		Cut               string
		Copy              string
		Paste             string
		SelectAll         string
		DuplicateLine     string
		Find              string
		Replace           string
		FindInFolder      string
		Paragraph         string
		Heading1          string
		Heading2          string
		Heading3          string
		Heading4          string
		Heading5          string
		Heading6          string
		PromoteHeading    string
		DemoteHeading     string
		Table             string
		CodeFence         string
		QuoteBlock        string
		OrderedList       string
		BulletList        string
		TaskList          string
		HorizontalRule    string
		FrontMatter       string
		Format            string
		Bold              string
		Italic            string
		Strikethrough     string
		Highlight         string
		InlineCode        string
		Hyperlink         string
		Image             string
		ClearFormat       string
		View              string
		LiveMode          string
		SplitMode         string
		SourceMode        string
		ReadMode          string
		FocusMode         string
		TypewriterMode    string
		ToggleSidebar     string
		ToggleTabBar      string
		ToggleToolbar     string
		CenterWindow      string
		ShowFiles         string
		ShowOutline       string
		ShowGitGraph      string
		ExpandGitGraph    string
		CommandPalette    string
		AppMenu           string
		Theme             string
		Help              string
		MarkdownReference string
		About             string
	}

	Toolbar struct {
		NewTab      string
		OpenFile    string
		OpenFolder  string
		Save        string
		ExportHTML  string
		Heading     string
		Bold        string
		Italic      string
		Strike      string
		Code        string
		CodeFence   string
		Quote       string
		BulletList  string
		OrderedList string
		TaskList    string
		Table       string
		Link        string
		Rule        string
		Find        string
		Preferences string
		LiveMode    string
		SplitMode   string
		SourceMode  string
		ReadMode    string
	}

	Sidebar struct {
		Files              string
		Outline            string
		Search             string
		GitGraph           string
		OpenedFiles        string
		ProjectFolder      string
		NoFolderOpen       string
		OpenFolderAction   string
		NewFile            string
		NewFolder          string
		Refresh            string
		CloseFolder        string
		Rename             string
		Delete             string
		EmptyOutline       string
		SearchPlaceholder  string
		SearchHint         string
		SearchNoFolder     string
		SearchNoResults    string
		SearchMatchesCount string // Format verbs: %d matches, %d files.
		FileNamePrompt     string
		FolderNamePrompt   string
		Create             string
		Cancel             string
	}

	Tabs struct {
		Untitled     string
		NoTabsOpen   string
		Close        string
		CloseOthers  string
		CloseSaved   string
		UnsavedBadge string
	}

	Editor struct {
		Placeholder       string
		EmptyStateTitle   string
		EmptyStateHint    string
		PreviewHeader     string
		SourceHeader      string
		ReadOnlyBanner    string
		FocusBanner       string
		FindPlaceholder   string
		ReplaceWith       string
		FindPrev          string
		FindNext          string
		ReplaceOne        string
		ReplaceAll        string
		CaseSensitive     string
		NoMatches         string
		MatchCounter      string // Format verbs: %d current, %d total.
		CloseBar          string
		CommandPrompt     string
		NoMatchingCommand string
	}

	Status struct {
		LineCol            string // Format verbs: %d line, %d column.
		Words              string // Format verb: %d words.
		WordCounterCompact string // Compact titlebar pill; format verb: %d words.
		StatisticsTitle    string
		ViewSection        string
		Characters         string // Format verb: %d characters.
		Paragraphs         string // Format verb: %d paragraphs.
		ReadingTime        string // Format verb: %d minutes.
		Saved              string
		Modified           string
		AutoSaveOn         string
		UTF8               string
	}

	Preferences struct {
		Title             string
		Close             string
		ResetDefaults     string
		General           string
		Appearance        string
		EditorSection     string
		MarkdownSection   string
		Language          string
		Theme             string
		AutoSave          string
		FontSize          string
		CodeFontSize      string
		LineHeight        string
		TabSize           string
		WordWrap          string
		ShowLineNumbers   string
		ShowToolbar       string
		ShowStatusBar     string
		DefaultEditMode   string
		EndOfLine         string
		BulletMarker      string
		TrimTrailingSpace string
	}

	Dialog struct {
		UnsavedTitle    string
		UnsavedMessage  string // Format verb: %s document name.
		Save            string
		DontSave        string
		Cancel          string
		ConfirmDelete   string // Format verb: %s target name.
		Delete          string
		ExportSuccess   string // Format verb: %s file path.
		SaveError       string // Format verb: %s error detail.
		OpenError       string // Format verb: %s error detail.
		AboutTitle      string
		AboutBody       string
		InsertTable     string
		Rows            string
		Columns         string
		Insert          string
		InsertLink      string
		LinkText        string
		LinkURL         string
		MarkdownGuide   string
		ReferenceSample string
	}

	GitGraph struct {
		Title              string
		SourceControlTitle string
		OpenGitGraph       string
		StagedChanges      string
		WorkingChanges     string
		CleanWorkingTree   string
		RepoLabel          string
		BranchesLabel      string
		ShowRemoteBranches string
		ReadOnlyBadge      string
		ExpandView         string
		BackToEditor       string
		Refresh            string
		AllBranches        string
		IncludeRemotes     string
		SearchPlaceholder  string
		NoFolderTitle      string
		NoFolderHint       string
		NotRepoTitle       string
		NotRepoHint        string
		GitMissingTitle    string
		GitMissingHint     string
		EmptyRepo          string
		Loading            string
		LoadingDetail      string
		LoadingDiff        string
		UncommittedChanges string // Format verb: %d file count.
		LoadMore           string
		NoMatchingCommits  string
		CommitsCount       string // Format verb: %d commit count.
		FilteredCount      string // Format verbs: %d matched, %d total.
		ColGraph           string
		ColDescription     string
		ColDate            string
		ColAuthor          string
		ColCommit          string
		CommitDetails      string
		ChangedFiles       string // Format verb: %d file count.
		NoFileSelected     string
		SelectCommitHint   string
		BinaryFile         string
		EmptyDiff          string
		DiffTruncated      string // Format verb: %d line count.
		AuthorLabel        string
		CommitterLabel     string
		ParentsLabel       string
		CopyHash           string
		CopyShortHash      string
		CopySubject        string
		CopyMessage        string
		CopiedToast        string
		OpenFileInEditor   string
		ViewDiff           string
		WrapLines          string
		DetachedHead       string
		StagedBadge        string
		UnstagedBadge      string
		UntrackedBadge     string
		JustNow            string
		MinutesAgo         string // Format verb: %d minutes.
		HoursAgo           string // Format verb: %d hours.
		DaysAgo            string // Format verb: %d days.
	}
}

var activeLocale atomic.Value

func init() {
	activeLocale.Store(LocaleZhCN)
}

// NormalizeLocale maps empty, regional, or unknown tags onto a supported code,
// defaulting to LocaleZhCN.
func NormalizeLocale(code string) string {
	switch code {
	case "en", "en-US", "en-GB":
		return LocaleEn
	case "", "zh", "zh-CN", "zh_CN", "zh-Hans":
		return LocaleZhCN
	default:
		return LocaleZhCN
	}
}

// SetLocale switches the process-wide active locale and returns the normalized
// locale code applied.
func SetLocale(code string) string {
	norm := NormalizeLocale(code)
	activeLocale.Store(norm)
	return norm
}

// CurrentLocale returns the active normalized locale code.
func CurrentLocale() string {
	if v, ok := activeLocale.Load().(string); ok && v != "" {
		return v
	}
	return LocaleZhCN
}

// T returns the translation catalog for the active locale.
func T() *Catalog {
	return For(CurrentLocale())
}

// For returns the translation catalog for the given locale code, falling back
// to Simplified Chinese.
func For(code string) *Catalog {
	if NormalizeLocale(code) == LocaleEn {
		return &enCatalog
	}
	return &zhCNCatalog
}

var zhCNCatalog = func() Catalog {
	var c Catalog
	c.AppName = "MarkText"

	c.Menu.File = "文件"
	c.Menu.NewTab = "新建标签页"
	c.Menu.OpenFile = "打开文件…"
	c.Menu.OpenFolder = "打开文件夹…"
	c.Menu.OpenRecent = "打开最近"
	c.Menu.ClearRecent = "清除最近使用"
	c.Menu.Save = "保存"
	c.Menu.SaveAs = "另存为…"
	c.Menu.SaveAll = "保存全部"
	c.Menu.AutoSave = "自动保存"
	c.Menu.ExportHTML = "导出为 HTML…"
	c.Menu.Preferences = "偏好设置…"
	c.Menu.CloseTab = "关闭标签页"
	c.Menu.Quit = "退出"

	c.Menu.Edit = "编辑"
	c.Menu.Undo = "撤销"
	c.Menu.Redo = "重做"
	c.Menu.Cut = "剪切"
	c.Menu.Copy = "复制"
	c.Menu.Paste = "粘贴"
	c.Menu.SelectAll = "全选"
	c.Menu.DuplicateLine = "复制当前行"
	c.Menu.Find = "查找…"
	c.Menu.Replace = "替换…"
	c.Menu.FindInFolder = "在文件夹中查找…"

	c.Menu.Paragraph = "段落"
	c.Menu.Heading1 = "标题 1"
	c.Menu.Heading2 = "标题 2"
	c.Menu.Heading3 = "标题 3"
	c.Menu.Heading4 = "标题 4"
	c.Menu.Heading5 = "标题 5"
	c.Menu.Heading6 = "标题 6"
	c.Menu.PromoteHeading = "提升标题级别"
	c.Menu.DemoteHeading = "降低标题级别"
	c.Menu.Table = "插入表格"
	c.Menu.CodeFence = "代码围栏"
	c.Menu.QuoteBlock = "引用块"
	c.Menu.OrderedList = "有序列表"
	c.Menu.BulletList = "无序列表"
	c.Menu.TaskList = "任务列表"
	c.Menu.HorizontalRule = "水平分割线"
	c.Menu.FrontMatter = "前置元数据"

	c.Menu.Format = "格式"
	c.Menu.Bold = "粗体"
	c.Menu.Italic = "斜体"
	c.Menu.Strikethrough = "删除线"
	c.Menu.Highlight = "高亮"
	c.Menu.InlineCode = "行内代码"
	c.Menu.Hyperlink = "超链接"
	c.Menu.Image = "图片"
	c.Menu.ClearFormat = "清除格式"

	c.Menu.View = "视图"
	c.Menu.LiveMode = "实时预览模式"
	c.Menu.SplitMode = "分屏预览模式"
	c.Menu.SourceMode = "源码模式"
	c.Menu.ReadMode = "阅读模式"
	c.Menu.FocusMode = "专注模式"
	c.Menu.TypewriterMode = "打字机模式"
	c.Menu.ToggleSidebar = "切换侧边栏"
	c.Menu.ToggleTabBar = "切换标签栏"
	c.Menu.ToggleToolbar = "切换工具栏"
	c.Menu.CenterWindow = "动态居中窗口"
	c.Menu.ShowFiles = "显示文件树"
	c.Menu.ShowOutline = "显示大纲目录"
	c.Menu.ShowGitGraph = "显示 Git 图谱"
	c.Menu.ExpandGitGraph = "在主区域打开 Git 图谱"
	c.Menu.CommandPalette = "命令面板…"
	c.Menu.AppMenu = "主菜单"

	c.Menu.Theme = "主题"
	c.Menu.Help = "帮助"
	c.Menu.MarkdownReference = "Markdown 语法示例"
	c.Menu.About = "关于 MarkText"

	c.Toolbar.NewTab = "新建"
	c.Toolbar.OpenFile = "打开"
	c.Toolbar.OpenFolder = "文件夹"
	c.Toolbar.Save = "保存"
	c.Toolbar.ExportHTML = "导出 HTML"
	c.Toolbar.Heading = "标题"
	c.Toolbar.Bold = "粗体"
	c.Toolbar.Italic = "斜体"
	c.Toolbar.Strike = "删除线"
	c.Toolbar.Code = "代码"
	c.Toolbar.CodeFence = "代码块"
	c.Toolbar.Quote = "引用"
	c.Toolbar.BulletList = "列表"
	c.Toolbar.OrderedList = "编号"
	c.Toolbar.TaskList = "待办"
	c.Toolbar.Table = "表格"
	c.Toolbar.Link = "链接"
	c.Toolbar.Rule = "分割线"
	c.Toolbar.Find = "查找"
	c.Toolbar.Preferences = "设置"
	c.Toolbar.LiveMode = "实时预览"
	c.Toolbar.SplitMode = "分屏"
	c.Toolbar.SourceMode = "源码"
	c.Toolbar.ReadMode = "阅读"

	c.Sidebar.Files = "文件"
	c.Sidebar.Outline = "大纲"
	c.Sidebar.Search = "搜索"
	c.Sidebar.GitGraph = "Git 图谱"
	c.Sidebar.OpenedFiles = "已打开的文件"
	c.Sidebar.ProjectFolder = "工作区目录"
	c.Sidebar.NoFolderOpen = "尚未打开任何文件夹"
	c.Sidebar.OpenFolderAction = "打开文件夹…"
	c.Sidebar.NewFile = "新建文件"
	c.Sidebar.NewFolder = "新建目录"
	c.Sidebar.Refresh = "刷新"
	c.Sidebar.CloseFolder = "关闭文件夹"
	c.Sidebar.Rename = "重命名"
	c.Sidebar.Delete = "删除"
	c.Sidebar.EmptyOutline = "当前文档暂无标题"
	c.Sidebar.SearchPlaceholder = "在文件夹中搜索…"
	c.Sidebar.SearchHint = "输入关键词在当前目录中检索"
	c.Sidebar.SearchNoFolder = "请先打开一个文件夹后再进行全局搜索"
	c.Sidebar.SearchNoResults = "未找到匹配结果"
	c.Sidebar.SearchMatchesCount = "在 %d 个文件中找到 %d 处匹配"
	c.Sidebar.FileNamePrompt = "输入新文件名（例如 notes.md）"
	c.Sidebar.FolderNamePrompt = "输入新目录名称"
	c.Sidebar.Create = "创建"
	c.Sidebar.Cancel = "取消"

	c.Tabs.Untitled = "未命名"
	c.Tabs.NoTabsOpen = "当前没有打开的标签页"
	c.Tabs.Close = "关闭"
	c.Tabs.CloseOthers = "关闭其他"
	c.Tabs.CloseSaved = "关闭已保存"
	c.Tabs.UnsavedBadge = "未保存"

	c.Editor.Placeholder = "在此开始输入 Markdown 内容…"
	c.Editor.EmptyStateTitle = "欢迎使用 MarkText 原生版"
	c.Editor.EmptyStateHint = "基于 MyGo GPU 原生渲染 · 按 Ctrl+N 新建文档，或点击左侧打开文件与目录"
	c.Editor.PreviewHeader = "Markdown 渲染预览"
	c.Editor.SourceHeader = "Markdown 源码"
	c.Editor.ReadOnlyBanner = "阅读模式（只读）— 切换至实时预览或源码模式即可继续编辑"
	c.Editor.FocusBanner = "专注模式已开启"
	c.Editor.FindPlaceholder = "查找内容…"
	c.Editor.ReplaceWith = "替换为…"
	c.Editor.FindPrev = "上一个"
	c.Editor.FindNext = "下一个"
	c.Editor.ReplaceOne = "替换"
	c.Editor.ReplaceAll = "全部替换"
	c.Editor.CaseSensitive = "区分大小写"
	c.Editor.NoMatches = "无匹配"
	c.Editor.MatchCounter = "%d / %d"
	c.Editor.CloseBar = "关闭"
	c.Editor.CommandPrompt = "输入命令关键词筛选…"
	c.Editor.NoMatchingCommand = "没有匹配的命令"

	c.Status.LineCol = "行 %d，列 %d"
	c.Status.Words = "字数 %d"
	c.Status.WordCounterCompact = "%d 字"
	c.Status.StatisticsTitle = "文档统计"
	c.Status.ViewSection = "视图模式"
	c.Status.Characters = "字符 %d"
	c.Status.Paragraphs = "段落 %d"
	c.Status.ReadingTime = "约 %d 分钟阅读"
	c.Status.Saved = "已保存"
	c.Status.Modified = "未保存修改"
	c.Status.AutoSaveOn = "自动保存已启用"
	c.Status.UTF8 = "UTF-8"

	c.Preferences.Title = "偏好设置"
	c.Preferences.Close = "完成"
	c.Preferences.ResetDefaults = "恢复默认设置"
	c.Preferences.General = "通用"
	c.Preferences.Appearance = "外观与主题"
	c.Preferences.EditorSection = "编辑器"
	c.Preferences.MarkdownSection = "Markdown 与文件"
	c.Preferences.Language = "界面语言"
	c.Preferences.Theme = "界面主题"
	c.Preferences.AutoSave = "自动保存修改"
	c.Preferences.FontSize = "正文字体大小"
	c.Preferences.CodeFontSize = "代码字体大小"
	c.Preferences.LineHeight = "正文行高"
	c.Preferences.TabSize = "缩进空格数 (Tab)"
	c.Preferences.WordWrap = "自动换行"
	c.Preferences.ShowLineNumbers = "显示行号"
	c.Preferences.ShowToolbar = "显示快捷工具栏"
	c.Preferences.ShowStatusBar = "显示底部状态栏"
	c.Preferences.DefaultEditMode = "默认编辑视图"
	c.Preferences.EndOfLine = "默认换行符"
	c.Preferences.BulletMarker = "无序列表符号"
	c.Preferences.TrimTrailingSpace = "保存时确保文件末尾换行"

	c.Dialog.UnsavedTitle = "保存修改"
	c.Dialog.UnsavedMessage = "文档“%s”含有未保存的更改，是否在关闭前保存？"
	c.Dialog.Save = "保存"
	c.Dialog.DontSave = "放弃保存"
	c.Dialog.Cancel = "取消"
	c.Dialog.ConfirmDelete = "确定要删除“%s”吗？此操作不可撤销。"
	c.Dialog.Delete = "删除"
	c.Dialog.ExportSuccess = "已成功导出 HTML 至：%s"
	c.Dialog.SaveError = "保存文件失败：%s"
	c.Dialog.OpenError = "打开失败：%s"
	c.Dialog.AboutTitle = "关于 MarkText"
	c.Dialog.AboutBody = "MarkText 原生桌面版\n基于 Go 与 MyGo (github.com/egoist/mygo/ui) GPU 原生界面引擎构建，完全移除 Electron 与浏览器内核依赖。\n开源许可证：MIT License"
	c.Dialog.InsertTable = "插入 Markdown 表格"
	c.Dialog.Rows = "行数"
	c.Dialog.Columns = "列数"
	c.Dialog.Insert = "插入"
	c.Dialog.InsertLink = "插入超链接"
	c.Dialog.LinkText = "链接文本"
	c.Dialog.LinkURL = "链接地址"
	c.Dialog.MarkdownGuide = "Markdown 语法示例.md"
	c.Dialog.ReferenceSample = `# MarkText 原生版 — Markdown 语法指南

欢迎使用基于 **MyGo 原生 GPU 渲染** 的 **MarkText** 编辑器！默认界面语言为**简体中文**。

## 1. 文本格式

支持 **粗体文本**、*斜体文本*、~~删除线~~、==高亮标记== 以及 ` + "`行内代码`" + `。
你也可以插入超链接：[访问 MarkText 仓库](https://github.com/marktext/marktext)。

## 2. 列表与待办事项

- 无序列表项一
- 无序列表项二
  - 嵌套子项

1. 第一步：彻底移除 Electron 依赖
2. 第二步：采用 MyGo 原生 UI 组件渲染
3. 第三步：默认启用简体中文界面

- [x] 完成 Go 原生架构迁移
- [x] 默认简体中文支持
- [ ] 开始流畅写作

## 3. 引用与提示

> 简洁优雅、专注写作速度与原生体验的下一代开源 Markdown 编辑器。

## 4. 代码围栏

` + "```go" + `
package main

import "fmt"

func main() {
	fmt.Println("你好，MarkText MyGo 原生版！")
}
` + "```" + `

## 5. 数据表格

| 特性 | 旧架构 (Electron) | 新架构 (MyGo 原生) |
| :--- | :--- | :--- |
| 渲染引擎 | Chromium WebView | GPU 原生绘制 (Direct3D / Metal / OpenGL) |
| 内存占用 | 数百 MB | 极低原生占用 |
| 默认语言 | 英文 (en) | 简体中文 (zh-CN) |
`

	c.GitGraph.Title = "Git 图谱"
	c.GitGraph.SourceControlTitle = "源代码管理"
	c.GitGraph.OpenGitGraph = "打开 Git 图谱"
	c.GitGraph.StagedChanges = "暂存的更改"
	c.GitGraph.WorkingChanges = "更改"
	c.GitGraph.CleanWorkingTree = "工作区干净，暂无未提交更改"
	c.GitGraph.RepoLabel = "仓库："
	c.GitGraph.BranchesLabel = "分支："
	c.GitGraph.ShowRemoteBranches = "显示远程分支"
	c.GitGraph.ReadOnlyBadge = "只读"
	c.GitGraph.ExpandView = "在主区域展开"
	c.GitGraph.BackToEditor = "返回编辑器"
	c.GitGraph.Refresh = "刷新"
	c.GitGraph.AllBranches = "所有分支"
	c.GitGraph.IncludeRemotes = "远程分支"
	c.GitGraph.SearchPlaceholder = "筛选提交、作者、Hash 或分支…"
	c.GitGraph.NoFolderTitle = "尚未打开文件夹"
	c.GitGraph.NoFolderHint = "打开包含 Git 仓库的文件夹即可查看提交图谱"
	c.GitGraph.NotRepoTitle = "当前文件夹不是 Git 仓库"
	c.GitGraph.NotRepoHint = "未在当前目录或上级目录检测到 .git 仓库"
	c.GitGraph.GitMissingTitle = "未检测到 Git 命令"
	c.GitGraph.GitMissingHint = "请确认系统已安装 git 并已加入 PATH 环境变量"
	c.GitGraph.EmptyRepo = "该仓库暂无提交记录"
	c.GitGraph.Loading = "正在加载提交图谱…"
	c.GitGraph.LoadingDetail = "正在加载提交详情…"
	c.GitGraph.LoadingDiff = "正在加载文件差异…"
	c.GitGraph.UncommittedChanges = "未提交的更改 (%d)"
	c.GitGraph.LoadMore = "加载更多提交"
	c.GitGraph.NoMatchingCommits = "没有匹配的提交记录"
	c.GitGraph.CommitsCount = "共 %d 条提交"
	c.GitGraph.FilteredCount = "匹配 %d / %d 条"
	c.GitGraph.ColGraph = "图谱"
	c.GitGraph.ColDescription = "描述"
	c.GitGraph.ColDate = "日期"
	c.GitGraph.ColAuthor = "作者"
	c.GitGraph.ColCommit = "提交"
	c.GitGraph.CommitDetails = "提交详情"
	c.GitGraph.ChangedFiles = "变更文件 (%d)"
	c.GitGraph.NoFileSelected = "选择左侧文件以查看差异"
	c.GitGraph.SelectCommitHint = "点击任意提交查看详情与变更文件"
	c.GitGraph.BinaryFile = "二进制文件，无法显示文本差异"
	c.GitGraph.EmptyDiff = "无文本差异内容"
	c.GitGraph.DiffTruncated = "差异内容过长，仅显示前 %d 行"
	c.GitGraph.AuthorLabel = "作者"
	c.GitGraph.CommitterLabel = "提交者"
	c.GitGraph.ParentsLabel = "父提交"
	c.GitGraph.CopyHash = "复制 Commit Hash"
	c.GitGraph.CopyShortHash = "复制短 Hash"
	c.GitGraph.CopySubject = "复制提交标题"
	c.GitGraph.CopyMessage = "复制完整提交信息"
	c.GitGraph.CopiedToast = "已复制到剪贴板"
	c.GitGraph.OpenFileInEditor = "在编辑器中打开"
	c.GitGraph.ViewDiff = "查看差异"
	c.GitGraph.WrapLines = "自动换行"
	c.GitGraph.DetachedHead = "游离 HEAD"
	c.GitGraph.StagedBadge = "已暂存"
	c.GitGraph.UnstagedBadge = "未暂存"
	c.GitGraph.UntrackedBadge = "未跟踪"
	c.GitGraph.JustNow = "刚刚"
	c.GitGraph.MinutesAgo = "%d 分钟前"
	c.GitGraph.HoursAgo = "%d 小时前"
	c.GitGraph.DaysAgo = "%d 天前"
	return c
}()

var enCatalog = func() Catalog {
	var c Catalog
	c.AppName = "MarkText"

	c.Menu.File = "File"
	c.Menu.NewTab = "New Tab"
	c.Menu.OpenFile = "Open File…"
	c.Menu.OpenFolder = "Open Folder…"
	c.Menu.OpenRecent = "Open Recent"
	c.Menu.ClearRecent = "Clear Recently Used"
	c.Menu.Save = "Save"
	c.Menu.SaveAs = "Save As…"
	c.Menu.SaveAll = "Save All"
	c.Menu.AutoSave = "Auto Save"
	c.Menu.ExportHTML = "Export as HTML…"
	c.Menu.Preferences = "Preferences…"
	c.Menu.CloseTab = "Close Tab"
	c.Menu.Quit = "Quit"

	c.Menu.Edit = "Edit"
	c.Menu.Undo = "Undo"
	c.Menu.Redo = "Redo"
	c.Menu.Cut = "Cut"
	c.Menu.Copy = "Copy"
	c.Menu.Paste = "Paste"
	c.Menu.SelectAll = "Select All"
	c.Menu.DuplicateLine = "Duplicate Line"
	c.Menu.Find = "Find…"
	c.Menu.Replace = "Replace…"
	c.Menu.FindInFolder = "Find in Folder…"

	c.Menu.Paragraph = "Paragraph"
	c.Menu.Heading1 = "Heading 1"
	c.Menu.Heading2 = "Heading 2"
	c.Menu.Heading3 = "Heading 3"
	c.Menu.Heading4 = "Heading 4"
	c.Menu.Heading5 = "Heading 5"
	c.Menu.Heading6 = "Heading 6"
	c.Menu.PromoteHeading = "Promote Heading"
	c.Menu.DemoteHeading = "Demote Heading"
	c.Menu.Table = "Insert Table"
	c.Menu.CodeFence = "Code Fence"
	c.Menu.QuoteBlock = "Quote Block"
	c.Menu.OrderedList = "Ordered List"
	c.Menu.BulletList = "Bullet List"
	c.Menu.TaskList = "Task List"
	c.Menu.HorizontalRule = "Horizontal Rule"
	c.Menu.FrontMatter = "Front Matter"

	c.Menu.Format = "Format"
	c.Menu.Bold = "Bold"
	c.Menu.Italic = "Italic"
	c.Menu.Strikethrough = "Strikethrough"
	c.Menu.Highlight = "Highlight"
	c.Menu.InlineCode = "Inline Code"
	c.Menu.Hyperlink = "Hyperlink"
	c.Menu.Image = "Image"
	c.Menu.ClearFormat = "Clear Formatting"

	c.Menu.View = "View"
	c.Menu.LiveMode = "Live Preview Mode"
	c.Menu.SplitMode = "Split Preview Mode"
	c.Menu.SourceMode = "Source Code Mode"
	c.Menu.ReadMode = "Reading Mode"
	c.Menu.FocusMode = "Focus Mode"
	c.Menu.TypewriterMode = "Typewriter Mode"
	c.Menu.ToggleSidebar = "Toggle Sidebar"
	c.Menu.ToggleTabBar = "Toggle Tab Bar"
	c.Menu.ToggleToolbar = "Toggle Toolbar"
	c.Menu.CenterWindow = "Center Window"
	c.Menu.ShowFiles = "Show Files"
	c.Menu.ShowOutline = "Show Outline"
	c.Menu.ShowGitGraph = "Show Git Graph"
	c.Menu.ExpandGitGraph = "Open Git Graph View"
	c.Menu.CommandPalette = "Command Palette…"
	c.Menu.AppMenu = "Menu"

	c.Menu.Theme = "Theme"
	c.Menu.Help = "Help"
	c.Menu.MarkdownReference = "Markdown Guide"
	c.Menu.About = "About MarkText"

	c.Toolbar.NewTab = "New"
	c.Toolbar.OpenFile = "Open"
	c.Toolbar.OpenFolder = "Folder"
	c.Toolbar.Save = "Save"
	c.Toolbar.ExportHTML = "Export HTML"
	c.Toolbar.Heading = "H"
	c.Toolbar.Bold = "Bold"
	c.Toolbar.Italic = "Italic"
	c.Toolbar.Strike = "Strike"
	c.Toolbar.Code = "Code"
	c.Toolbar.CodeFence = "Fence"
	c.Toolbar.Quote = "Quote"
	c.Toolbar.BulletList = "List"
	c.Toolbar.OrderedList = "1. List"
	c.Toolbar.TaskList = "Task"
	c.Toolbar.Table = "Table"
	c.Toolbar.Link = "Link"
	c.Toolbar.Rule = "Rule"
	c.Toolbar.Find = "Find"
	c.Toolbar.Preferences = "Settings"
	c.Toolbar.LiveMode = "Live"
	c.Toolbar.SplitMode = "Split"
	c.Toolbar.SourceMode = "Source"
	c.Toolbar.ReadMode = "Read"

	c.Sidebar.Files = "Files"
	c.Sidebar.Outline = "Outline"
	c.Sidebar.Search = "Search"
	c.Sidebar.GitGraph = "Git Graph"
	c.Sidebar.OpenedFiles = "Opened Files"
	c.Sidebar.ProjectFolder = "Workspace Folder"
	c.Sidebar.NoFolderOpen = "No folder opened"
	c.Sidebar.OpenFolderAction = "Open Folder…"
	c.Sidebar.NewFile = "New File"
	c.Sidebar.NewFolder = "New Folder"
	c.Sidebar.Refresh = "Refresh"
	c.Sidebar.CloseFolder = "Close Folder"
	c.Sidebar.Rename = "Rename"
	c.Sidebar.Delete = "Delete"
	c.Sidebar.EmptyOutline = "No headings in document"
	c.Sidebar.SearchPlaceholder = "Search in folder…"
	c.Sidebar.SearchHint = "Type keywords to search in folder"
	c.Sidebar.SearchNoFolder = "Open a folder first to search across files"
	c.Sidebar.SearchNoResults = "No results found"
	c.Sidebar.SearchMatchesCount = "%d matches across %d files"
	c.Sidebar.FileNamePrompt = "Enter new file name (e.g. notes.md)"
	c.Sidebar.FolderNamePrompt = "Enter new folder name"
	c.Sidebar.Create = "Create"
	c.Sidebar.Cancel = "Cancel"

	c.Tabs.Untitled = "Untitled"
	c.Tabs.NoTabsOpen = "You have no tabs open"
	c.Tabs.Close = "Close"
	c.Tabs.CloseOthers = "Close Others"
	c.Tabs.CloseSaved = "Close Saved"
	c.Tabs.UnsavedBadge = "Unsaved"

	c.Editor.Placeholder = "Start writing Markdown here…"
	c.Editor.EmptyStateTitle = "Welcome to MarkText Native"
	c.Editor.EmptyStateHint = "Powered by MyGo GPU UI · Press Ctrl+N for a new tab or open a file/folder"
	c.Editor.PreviewHeader = "Markdown Preview"
	c.Editor.SourceHeader = "Markdown Source"
	c.Editor.ReadOnlyBanner = "Reading Mode (Read-Only) — Switch to Live, Split, or Source mode to edit"
	c.Editor.FocusBanner = "Focus Mode Active"
	c.Editor.FindPlaceholder = "Find…"
	c.Editor.ReplaceWith = "Replace with…"
	c.Editor.FindPrev = "Prev"
	c.Editor.FindNext = "Next"
	c.Editor.ReplaceOne = "Replace"
	c.Editor.ReplaceAll = "Replace All"
	c.Editor.CaseSensitive = "Match Case"
	c.Editor.NoMatches = "No matches"
	c.Editor.MatchCounter = "%d / %d"
	c.Editor.CloseBar = "Close"
	c.Editor.CommandPrompt = "Type a command to filter…"
	c.Editor.NoMatchingCommand = "No matching commands"

	c.Status.LineCol = "Ln %d, Col %d"
	c.Status.Words = "Words %d"
	c.Status.WordCounterCompact = "W %d"
	c.Status.StatisticsTitle = "Document Statistics"
	c.Status.ViewSection = "View Mode"
	c.Status.Characters = "Chars %d"
	c.Status.Paragraphs = "Paras %d"
	c.Status.ReadingTime = "~%d min read"
	c.Status.Saved = "Saved"
	c.Status.Modified = "Modified"
	c.Status.AutoSaveOn = "Auto-Save"
	c.Status.UTF8 = "UTF-8"

	c.Preferences.Title = "Preferences"
	c.Preferences.Close = "Done"
	c.Preferences.ResetDefaults = "Restore Defaults"
	c.Preferences.General = "General"
	c.Preferences.Appearance = "Appearance"
	c.Preferences.EditorSection = "Editor"
	c.Preferences.MarkdownSection = "Markdown & Files"
	c.Preferences.Language = "Interface Language"
	c.Preferences.Theme = "Theme"
	c.Preferences.AutoSave = "Auto-save modified files"
	c.Preferences.FontSize = "Editor Font Size"
	c.Preferences.CodeFontSize = "Code Font Size"
	c.Preferences.LineHeight = "Line Height"
	c.Preferences.TabSize = "Tab Size (Spaces)"
	c.Preferences.WordWrap = "Word Wrap"
	c.Preferences.ShowLineNumbers = "Show Line Numbers"
	c.Preferences.ShowToolbar = "Show Formatting Toolbar"
	c.Preferences.ShowStatusBar = "Show Status Bar"
	c.Preferences.DefaultEditMode = "Default Editor Mode"
	c.Preferences.EndOfLine = "Default Line Ending"
	c.Preferences.BulletMarker = "Bullet List Marker"
	c.Preferences.TrimTrailingSpace = "Ensure trailing newline on save"

	c.Dialog.UnsavedTitle = "Save Changes"
	c.Dialog.UnsavedMessage = "Do you want to save the changes made to \"%s\"?"
	c.Dialog.Save = "Save"
	c.Dialog.DontSave = "Don't Save"
	c.Dialog.Cancel = "Cancel"
	c.Dialog.ConfirmDelete = "Delete \"%s\" permanently? This cannot be undone."
	c.Dialog.Delete = "Delete"
	c.Dialog.ExportSuccess = "Exported HTML to: %s"
	c.Dialog.SaveError = "Failed to save file: %s"
	c.Dialog.OpenError = "Failed to open: %s"
	c.Dialog.AboutTitle = "About MarkText"
	c.Dialog.AboutBody = "MarkText Native Desktop\nBuilt with Go and MyGo (github.com/egoist/mygo/ui) GPU rendering, completely free of Electron.\nLicense: MIT"
	c.Dialog.InsertTable = "Insert Markdown Table"
	c.Dialog.Rows = "Rows"
	c.Dialog.Columns = "Columns"
	c.Dialog.Insert = "Insert"
	c.Dialog.InsertLink = "Insert Hyperlink"
	c.Dialog.LinkText = "Link Text"
	c.Dialog.LinkURL = "URL"
	c.Dialog.MarkdownGuide = "Markdown Guide.md"
	c.Dialog.ReferenceSample = "# MarkText Native — Markdown Guide\n\nWelcome to **MarkText** built on **MyGo Native GPU UI**!\n"

	c.GitGraph.Title = "Git Graph"
	c.GitGraph.SourceControlTitle = "Source Control"
	c.GitGraph.OpenGitGraph = "Open Git Graph"
	c.GitGraph.StagedChanges = "Staged Changes"
	c.GitGraph.WorkingChanges = "Changes"
	c.GitGraph.CleanWorkingTree = "Working tree clean — no uncommitted changes"
	c.GitGraph.RepoLabel = "Repo:"
	c.GitGraph.BranchesLabel = "Branches:"
	c.GitGraph.ShowRemoteBranches = "Show Remote Branches"
	c.GitGraph.ReadOnlyBadge = "Read-Only"
	c.GitGraph.ExpandView = "Expand View"
	c.GitGraph.BackToEditor = "Back to Editor"
	c.GitGraph.Refresh = "Refresh"
	c.GitGraph.AllBranches = "All Branches"
	c.GitGraph.IncludeRemotes = "Remotes"
	c.GitGraph.SearchPlaceholder = "Filter commits, author, hash, branch…"
	c.GitGraph.NoFolderTitle = "No folder opened"
	c.GitGraph.NoFolderHint = "Open a folder inside a Git repository to view its commit graph"
	c.GitGraph.NotRepoTitle = "Not a Git Repository"
	c.GitGraph.NotRepoHint = "No .git repository was found in this folder or its parents"
	c.GitGraph.GitMissingTitle = "Git Not Available"
	c.GitGraph.GitMissingHint = "Install git and ensure it is available on PATH"
	c.GitGraph.EmptyRepo = "This repository has no commits yet"
	c.GitGraph.Loading = "Loading commit graph…"
	c.GitGraph.LoadingDetail = "Loading commit details…"
	c.GitGraph.LoadingDiff = "Loading file diff…"
	c.GitGraph.UncommittedChanges = "Uncommitted Changes (%d)"
	c.GitGraph.LoadMore = "Load More Commits"
	c.GitGraph.NoMatchingCommits = "No matching commits"
	c.GitGraph.CommitsCount = "%d commits"
	c.GitGraph.FilteredCount = "%d / %d matched"
	c.GitGraph.ColGraph = "Graph"
	c.GitGraph.ColDescription = "Description"
	c.GitGraph.ColDate = "Date"
	c.GitGraph.ColAuthor = "Author"
	c.GitGraph.ColCommit = "Commit"
	c.GitGraph.CommitDetails = "Commit Details"
	c.GitGraph.ChangedFiles = "Changed Files (%d)"
	c.GitGraph.NoFileSelected = "Select a file to view its diff"
	c.GitGraph.SelectCommitHint = "Select a commit to inspect details and changed files"
	c.GitGraph.BinaryFile = "Binary file — text diff not available"
	c.GitGraph.EmptyDiff = "No diff content"
	c.GitGraph.DiffTruncated = "Diff truncated to first %d lines"
	c.GitGraph.AuthorLabel = "Author"
	c.GitGraph.CommitterLabel = "Committer"
	c.GitGraph.ParentsLabel = "Parents"
	c.GitGraph.CopyHash = "Copy Commit Hash"
	c.GitGraph.CopyShortHash = "Copy Short Hash"
	c.GitGraph.CopySubject = "Copy Subject"
	c.GitGraph.CopyMessage = "Copy Full Message"
	c.GitGraph.CopiedToast = "Copied to clipboard"
	c.GitGraph.OpenFileInEditor = "Open in Editor"
	c.GitGraph.ViewDiff = "View Diff"
	c.GitGraph.WrapLines = "Wrap"
	c.GitGraph.DetachedHead = "Detached HEAD"
	c.GitGraph.StagedBadge = "Staged"
	c.GitGraph.UnstagedBadge = "Unstaged"
	c.GitGraph.UntrackedBadge = "Untracked"
	c.GitGraph.JustNow = "just now"
	c.GitGraph.MinutesAgo = "%dm ago"
	c.GitGraph.HoursAgo = "%dh ago"
	c.GitGraph.DaysAgo = "%dd ago"
	return c
}()
