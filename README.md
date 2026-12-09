# TNotes

A native, offline-first desktop editor for technical documentation — built with **Wails v2 (Go)**, **Bun**, **TypeScript**, **Svelte 5**, **CodeMirror 6**, **Goldmark**, and **KaTeX**.

Designed for solo maintainability, zero-CGO Windows builds, keyboard-first workflows, and Git-native collaboration (no proprietary cloud storage).

---

## Features

### Editor & Live Preview (Milestone 1)
- **Lightweight Native Desktop App:** Powered by Wails v2 + Windows Edge WebView2 (~23 MB `.exe`, zero CGO on Windows).
- **Workspace File Tree & Live Watcher:** Recursive workspace browsing with `fsnotify` live updates, file/folder creation, deletion, filtering, and external disk-change detection.
- **Multi-Tab Editing:** Dirty state tracking, middle-click close, and per-tab CodeMirror `EditorState` caching (preserves undo/redo history and cursor selections across tabs).
- **CodeMirror 6 + Lezer Highlighting:** Full Markdown editing with syntax highlighting for fenced code blocks (`Go`, `C/C++`, `JS/TS`, `Python`, `Java`, `Rust`, `SQL`, `JSON`, `HTML`, `CSS`, `YAML`).
- **Live Split Preview (Goldmark + KaTeX):**
  - Single-source-of-truth Markdown rendering in Go (`RenderMarkdown` via Wails IPC, ~50 ms debounce) with GFM tables, task lists, footnotes, and Chroma code highlighting.
  - Built-in Goldmark math parser protecting `$...$` and `$$...$$` formulas from Markdown emphasis/escaping, rendered offline via bundled KaTeX.
  - Bidirectional **synchronized scrolling** driven by `data-line` attributes injected by Goldmark.
  - Safe-by-default preview (raw unsafe HTML disabled against XSS).
- **Keyboard-First Command Palette:** Quick file opener (`Ctrl+P`) and command runner (`Ctrl+Shift+P`).
- **Future-Ready Renderer Architecture:** All rendering sits behind a `DocumentEngine` Go interface (`internal/renderer`), ready to plug in full `.tex` (LaTeX via Tectonic) alongside Markdown.

### Snippets, Code Notes & Export (Milestone 2)
- **Snippet System (`.yaml` & `.md` + CodeMirror 6 Tab-Stops):**
  - Store reusable snippets as `.yaml` (single or multi-snippet files) or `.md` (YAML frontmatter + body) in user config or workspace `.doceditor/snippets/` (workspace overrides user snippets for team sharing).
  - Wired directly into CodeMirror 6's native Tab-stop engine (`$1`, `${2:default}`, `$0` with `Tab` / `Shift-Tab` navigation) and trigger-based autocomplete (e.g. `!http`, `!table`, `!math`, `!note`, `!adr`).
  - Dedicated Snippets side panel (`Ctrl+Shift+K`) to browse, create, edit, delete, and insert snippets at cursor.
- **Code Notes with Pure-Go SQLite FTS5 (`modernc.org/sqlite`):**
  - Dedicated Code Notes side panel (`Ctrl+Shift+N`) with instant BM25-ranked FTS5 full-text search, clickable tag filter pills, language filtering, pinning, clipboard copy, and 1-click fenced code block insertion.
- **Standalone HTML Export:** Single 100% offline `.html` file with embedded light/dark CSS, Chroma syntax highlighting, optional Table of Contents (`H1`–`H3`), and embedded KaTeX CSS/JS + Base64 `.woff2` fonts (included automatically when math is present).
- **Headless Edge/Chromium PDF Export:** Print-styled HTML template with optional cover page, Table of Contents, and `@page` CSS (A4/Letter, running header, `Page X / Y` numbering) rendered via headless Microsoft Edge/Chromium (`--print-to-pdf`), with automatic browser discovery (`msedge.exe`, `EdgeCore`, `chrome.exe`, or custom path override).

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Desktop Shell** | Wails v2 (Go) — Edge WebView2 (Windows) / WebKit2GTK (Linux) |
| **Frontend** | Bun + TypeScript + Svelte 5 (Runes) + Vite |
| **Editor** | CodeMirror 6 + Lezer language grammars |
| **Markdown & Math** | `github.com/yuin/goldmark` + `chroma/v2` (Go) + KaTeX (JS) |
| **File Watching** | `github.com/fsnotify/fsnotify` |
| **Snippets & Notes** | YAML/Markdown + pure-Go SQLite FTS5 (`modernc.org/sqlite`) |
| **Export** | Standalone HTML + Headless Edge/Chromium (`--print-to-pdf`) |
| **Git Integration** *(M3)* | Local `git` CLI via `os/exec` (no `libgit2`/CGO) |
| **Licensing** *(M4)* | Go API + PostgreSQL + offline `crypto/ed25519` verification |

---

## Project Structure

```text
TNotes/
├── main.go                    # Wails entry point & window configuration
├── wails.json                 # Wails config (uses Bun for frontend build/dev)
├── internal/
│   ├── app/                   # Wails bindings, workspace file ops, fsnotify watcher & M2 APIs
│   ├── renderer/              # DocumentEngine interface + Goldmark/Math/Chroma implementation
│   ├── snippets/              # YAML/MD snippet manager + pure-Go SQLite FTS5 code notes store
│   ├── export/                # Standalone HTML bundler (embedded KaTeX) & headless PDF pipeline
│   ├── git/                   # Local git CLI wrapper (Milestone 3)
│   └── license/               # Offline Ed25519 license verification (Milestone 4)
└── frontend/                  # Bun + TypeScript + Svelte 5 + CodeMirror 6
    ├── package.json
    └── src/
        ├── editor/            # CodeMirror 6 setup, Lezer languages, Tab-stop snippets & EditorPane
        ├── preview/           # Live preview pane, KaTeX & data-line scroll sync
        ├── components/        # Sidebar, NotesPanel, SnippetsPanel, ExportModal, TabBar, CommandPalette, StatusBar
        ├── git/               # Git UI panel (Milestone 3)
        ├── stores/            # Svelte 5 reactive workspace store
        └── lib/               # Wails IPC adapter & shared types
```

---

## Getting Started

### Prerequisites

- **Go** 1.25+
- **Wails CLI v2:** `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Bun** 1.2+
- **Linux / WSLg only (for native Linux builds or `wails dev`):** `libgtk-3-dev` and `libwebkit2gtk-4.0-dev`
- **Windows installer (Milestone 4):** `nsis` (`makensis`)

### Development

```bash
# Run native app with live frontend/backend reload
wails dev
```

### Building

```bash
# Production Windows binary (pure Go, CGO_ENABLED=0 — works natively or cross-compiled from Linux/WSL2)
wails build -clean -platform windows/amd64

# Production Linux binary
wails build -platform linux/amd64
```

Compiled binaries are written to `build/bin/`.

### Testing & Verification

```bash
# Go tests (with race detector) & pure-Go Windows verification
go test -race ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
go vet ./...
golangci-lint run

# Frontend tests, type-check & production bundle
cd frontend
bun install
bun test
bun run check
bun run build
```

---

## Keyboard Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `Ctrl+P` | Quick Open file |
| `Ctrl+Shift+P` | Open Command Palette |
| `Ctrl+S` | Save active file |
| `Ctrl+Shift+S` | Save all open files |
| `Ctrl+Shift+E` | Toggle Workspace Files panel |
| `Ctrl+Shift+N` | Toggle Code Notes panel (SQLite FTS5) |
| `Ctrl+Shift+K` | Toggle Snippets panel (YAML/MD) |
| `Ctrl+E` | Open Export modal (HTML / PDF) |
| `Ctrl+B` | Toggle left sidebar |
| `Ctrl+\` | Toggle live preview pane |
| `Ctrl+W` | Close active tab |
| `Ctrl+F` | Find in active document |
| `Tab` / `Shift+Tab` | Navigate active CodeMirror snippet Tab-stops |

---

## Roadmap

See [`Spec.md`](./Spec.md) for the full specification and [`Agent.md`](./Agent.md) for engineering conventions.

- [x] **Milestone 1 — Writable MVP:** Wails + Bun + Svelte 5 setup, `fsnotify` file tree & tabs, CodeMirror 6 + Lezer, split live preview with Goldmark + KaTeX, bidirectional `data-line` scroll sync, Command Palette
- [x] **Milestone 2 — Code Notes, Snippets & Export:** YAML/MD snippets with CodeMirror Tab-stops, SQLite FTS5 code notes panel, standalone HTML & headless PDF export
- [ ] **Milestone 3 — Git Workflows & Team Workspaces:** Git status/stage/commit/branch/push/pull, `@codemirror/merge` side-by-side diff, `.doceditor/` shared workspace config, GitHub & GitLab PR/MR review integration
- [ ] **Milestone 4 — Enterprise Licensing & Release:** Go + PostgreSQL license portal, offline Ed25519 license verification, NSIS Windows installer, SHA-256 auto-updater

---

## License

[MIT](./LICENSE)
