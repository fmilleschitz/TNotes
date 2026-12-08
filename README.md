# TNotes

A native, offline-first desktop editor for technical documentation — built with **Wails v2 (Go)**, **Bun**, **TypeScript**, **Svelte 5**, **CodeMirror 6**, **Goldmark**, and **KaTeX**.

Designed for solo maintainability, zero-CGO Windows builds, keyboard-first workflows, and Git-native collaboration (no proprietary cloud storage).

---

## Features (Milestone 1 — MVP)

- **Lightweight Native Desktop App:** Powered by Wails v2 + Windows Edge WebView2 (~19 MB `.exe`, zero CGO on Windows).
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

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Desktop Shell** | Wails v2 (Go) — Edge WebView2 (Windows) / WebKit2GTK (Linux) |
| **Frontend** | Bun + TypeScript + Svelte 5 (Runes) + Vite |
| **Editor** | CodeMirror 6 + Lezer language grammars |
| **Markdown & Math** | `github.com/yuin/goldmark` + `chroma/v2` (Go) + KaTeX (JS) |
| **File Watching** | `github.com/fsnotify/fsnotify` |
| **Git Integration** *(M3)* | Local `git` CLI via `os/exec` (no `libgit2`/CGO) |
| **Snippets & Notes** *(M2)* | YAML/Markdown + pure-Go SQLite FTS5 (`modernc.org/sqlite`) |
| **Export** *(M2)* | Standalone HTML + Headless Edge/Chromium (`--print-to-pdf`) |
| **Licensing** *(M4)* | Go API + PostgreSQL + offline `crypto/ed25519` verification |

---

## Project Structure

```text
TNotes/
├── main.go                    # Wails entry point & window configuration
├── wails.json                 # Wails config (uses Bun for frontend build/dev)
├── internal/
│   ├── app/                   # Wails bindings, workspace file ops & fsnotify watcher
│   ├── renderer/              # DocumentEngine interface + Goldmark/Math/Chroma implementation
│   ├── git/                   # Local git CLI wrapper (Milestone 3)
│   ├── snippets/              # Snippets & SQLite FTS5 code notes (Milestone 2)
│   ├── export/                # Standalone HTML & headless PDF export (Milestone 2)
│   └── license/               # Offline Ed25519 license verification (Milestone 4)
└── frontend/                  # Bun + TypeScript + Svelte 5 + CodeMirror 6
    ├── package.json
    └── src/
        ├── editor/            # CodeMirror 6 setup, Lezer languages & EditorPane
        ├── preview/           # Live preview pane, KaTeX & data-line scroll sync
        ├── components/        # Sidebar, FileTreeNode, TabBar, CommandPalette, StatusBar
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

# Frontend type-check & production bundle
cd frontend
bun install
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
| `Ctrl+B` | Toggle file sidebar |
| `Ctrl+\` | Toggle live preview pane |
| `Ctrl+W` | Close active tab |
| `Ctrl+F` | Find in active document |

---

## Roadmap

See [`Spec.md`](./Spec.md) for the full specification and [`Agent.md`](./Agent.md) for engineering conventions.

- [x] **Milestone 1 — Writable MVP:** Wails + Bun + Svelte 5 setup, `fsnotify` file tree & tabs, CodeMirror 6 + Lezer, split live preview with Goldmark + KaTeX, bidirectional `data-line` scroll sync, Command Palette
- [ ] **Milestone 2 — Code Notes, Snippets & Export:** YAML/MD snippets with CodeMirror Tab-stops, SQLite FTS5 code notes panel, standalone HTML & headless PDF export
- [ ] **Milestone 3 — Git Workflows & Team Workspaces:** Git status/stage/commit/branch/push/pull, `@codemirror/merge` side-by-side diff, `.doceditor/` shared workspace config, GitHub & GitLab PR/MR review integration
- [ ] **Milestone 4 — Enterprise Licensing & Release:** Go + PostgreSQL license portal, offline Ed25519 license verification, NSIS Windows installer, SHA-256 auto-updater

---

## License

[MIT](./LICENSE)
