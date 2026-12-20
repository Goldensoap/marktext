# Development Rules

This file provides guidance to AI agents when working with code in this repository.

## Project Overview

MarkText is a cross-platform native Markdown editor built in pure Go on **MyGo** (`github.com/egoist/mygo/ui`). It renders directly onto the GPU (Direct3D 11 on Windows, Metal on macOS, OpenGL on Linux) with zero Electron, Chromium, HTML/JS, or CGO dependencies, and defaults to **Simplified Chinese (`zh-CN`)** out of the box.

- **Version**: `0.25.0` (see `mygo.json`)
- **License**: MIT
- **Default Locale**: Simplified Chinese (`zh-CN` / `zh-Hans`)

## Tech Stack

| Layer             | Technology                                                       |
| ----------------- | ---------------------------------------------------------------- |
| Language          | Go >= 1.27 (`CGO_ENABLED=0` compatible)                          |
| Native UI & Shell | MyGo `github.com/egoist/mygo` (`ui`, `ui/richtext`, `ui/editor`, `ui/markdown`, `ui/command`) |
| Packaging & CLI   | `go tool mygo` (`github.com/egoist/mygo/cmd/mygo`)               |
| Unit & UI Tests   | Go standard `testing` + `ui.NewTester` headless GPU-free UI testing |

## Directory Structure

```text
<repo-root>/
  go.mod / go.sum           Go module definition and pinned mygo CLI tool
  mygo.json                 MyGo application metadata, icon, and .md file associations
  main.go                   Application entrypoint, single-instance lock, window creation
  resources/
    icon.png                Application icon consumed by `mygo build` / `mygo dev`
  assets/                   Additional icon formats (.ico, .icns, .png)
  docs/                     Repository assets and README translations
  internal/
    i18n/                   Typed localization catalogs (default: zh-CN, plus en)
    config/                 Persistent preferences & recent workspace history (default zh-CN)
    theme/                  Built-in MarkText color palettes (Cadmium, Graphite, Ulysses, One Dark, Tokyo Night)
    markdown/               CJK-aware stats, ATX/Setext outline parser, formatting transforms, standalone HTML export
    document/               Multi-tab manager synchronizing ui/richtext (WYSIWYG) and ui/editor (Source/Split)
    workspace/              Project directory tree loader, file creation, and multi-file search
    app/                    MyGo native UI views, OS menu bar, modals, command palette, and actions
```

## Development Workflow

```bash
# Run in development mode with live reload
go tool mygo dev

# Run directly with Go
go run .

# Check system dependencies
go tool mygo doctor

# Format Go code
gofmt -w .

# Static analysis
go vet ./...

# Run all unit and headless UI tests
go test -v ./...

# Package native desktop binary / installer into dist/
go tool mygo build
```

## Code Style & Rules

- Format all Go files with `gofmt`.
- Default interface language and newly initialized configurations must always resolve to Simplified Chinese (`zh-CN`).
- Do not introduce Electron, Node.js, WebView wrappers, or CGO dependencies.

### Conditions and operation handlers

- Keep conditions and logical expressions free of state-changing operations. Determine whether an operation applies with a pure query or prepared data, then execute it explicitly in the corresponding branch.
- Do not combine mutation and dispatch in a helper that returns a boolean meaning "handled" or "not handled". Operation handlers should return nothing (or `error`); keep their applicability checks separate.
- External APIs (such as filesystem or OS calls) may report success or failure. Capture that result in a variable before checking it; do not hide the API call inside the `if` condition.

### Comments

Follow `.github/COMMENTING-GUIDELINES.md` for every comment you write. Comments must describe what isn't obvious from the code — rationale, units, invariants, ownership, or abstractions — and never restate the code.
