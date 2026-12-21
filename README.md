<p align="center"><img src="docs/assets/logo-small.png" alt="MarkText" width="100" height="100"></p>

<h1 align="center">MarkText（MyGo 原生版）</h1>

<div align="center">
  <strong>轻量、极速、纯 Go GPU 原生渲染的开源 Markdown 编辑器</strong><br>
  彻底移除 Electron 与浏览器内核依赖，源自 <a href="https://github.com/marktext/marktext">marktext/marktext</a> 并基于 <a href="https://github.com/egoist/mygo">MyGo (`mygo/ui`)</a> 重构，开箱默认<strong>简体中文</strong>。<br>
  <sub>支持 Windows、macOS 和 Linux（纯 Go，零 CGO）。</sub>
</div>

---

## 核心特性

- **零 Electron · 纯 Go GPU 原生界面**：完全基于 `github.com/egoist/mygo/ui` 原生组件在系统 GPU（Windows Direct3D 11 / macOS Metal / Linux OpenGL）上直接绘制，无 Chromium、无 WebView、瞬时启动、极低内存占用。
- **默认简体中文**：菜单栏、快捷工具栏、侧边栏、偏好设置、命令面板、状态栏与默认配置开箱即为简体中文（`zh-CN`），同时支持在偏好设置中一键实时切换中/英文界面。
- **四种无缝编辑与阅读模式**：
  - **实时预览（所见即所得）**：基于 `ui/richtext` 原生富文本引擎，支持 Markdown 实时输入语法（标题、列表、任务清单、引用、代码块、表格、行内样式）与中文输入法（IME）光标跟随。
  - **分屏预览模式**：左侧 `ui/editor` 源码高亮编辑（支持中文标点避头尾自动换行、行号、内置查找替换），右侧 `ui/markdown` 实时渲染预览（支持任务列表点击勾选联动）。
  - **源码模式**：专注纯文本 Markdown 高亮编辑，保持未修改文件的原始排版与换行符（`LF` / `CRLF`）。
  - **阅读模式**：只读沉浸式渲染视图，支持专注模式居中版心与打字机留白。
- **工作区与多标签管理**：多标签页编辑、未保存状态提示与关闭保护、自动保存、项目文件夹树、实时文档标题大纲（H1–H6 点击跳转）、跨文件全文搜索、命令面板（`Ctrl+Shift+P` / `F1`）。
- **经典 MarkText 主题与 HTML 导出**：内置 **Cadmium 浅色**、**Graphite 浅色**、**Ulysses 浅色**、**Cadmium 深色**、**One Dark**、**Tokyo Night** 六款经典配色，支持一键导出独立排版的 HTML 文件。

## 环境要求

- **Go 1.27+**（无需 Node.js、无需 Bun、无需 CGO 编译器）

## 开发与构建

```bash
# 检查开发环境
go tool mygo doctor

# 启动开发模式（支持热重载）
go tool mygo dev

# 或直接通过 Go 运行（可传入要打开的 Markdown 文件或工作区目录）
go run .
go run . ./README.md

# 运行全部单元测试与无头原生 UI 测试
go test -v ./...

# 打包原生桌面端应用与安装包（输出至 dist/）
go tool mygo build
```

## 目录结构

- `main.go`：程序入口、单实例锁、命令行路径解析与原生窗口初始化
- `mygo.json`：MyGo 打包元数据、图标与 `.md` 文件关联配置
- `internal/i18n`：多语言词典（默认 `zh-CN` 简体中文，内置 `en` 英文）
- `internal/config`：用户偏好设置与最近文件持久化
- `internal/theme`：MarkText 经典浅色与深色主题调色板
- `internal/markdown`：中日韩感知字数统计、大纲提取、格式转换与独立 HTML 导出
- `internal/document`：多标签页缓冲管理与所见即所得/源码双向无损同步
- `internal/workspace`：文件夹目录树管理与工作区跨文件搜索
- `internal/app`：基于 `mygo/ui` 的主窗口视图、侧边栏、工具栏、系统菜单与模态弹窗

## 致谢

- [marktext/marktext](https://github.com/marktext/marktext)：本项目源自原版 MarkText，感谢原作者及开源社区在交互设计、经典主题配色与图标资源上的贡献。
- [egoist/mygo](https://github.com/egoist/mygo)：提供跨平台纯 Go GPU 原生界面与富文本渲染支持。

## 许可证

[MIT License](LICENSE)
