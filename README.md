# TNotes

A native, offline-first desktop editor for technical documentation — built with **Wails v2 (Go)**, **Bun**, **TypeScript**, **Svelte 5**, **CodeMirror 6**, **Goldmark**, and **KaTeX**.

Designed for solo maintainability, zero-CGO Windows builds, keyboard-first workflows, and Git-native collaboration (no proprietary cloud storage).

---

## Features

### Themes, Typography & Workspace Design
- **14 Curated Color Schemes (9 Dark, 5 Light):** `TNotes Midnight`, `Catppuccin Mocha`, `Tokyo Night`, `One Dark Pro`, `Nord`, `Dracula`, `Gruvbox Dark`, `GitHub Dark`, `Solarized Dark`, `GitHub Light`, `Catppuccin Latte`, `Solarized Light`, `Gruvbox Light`, and `Rosé Pine Dawn` — switched live across CodeMirror 6, Live Preview, Chroma syntax tokens, side-by-side Git Diff Viewer, inline review threads, and all UI chrome without losing editor undo history.
- **10 Writing & Preview Fonts (Offline Bundled `.woff2`):** Includes 7 offline-bundled fonts (`JetBrains Mono`, `Fira Code`, `IBM Plex Mono`, `Source Code Pro`, `Inter`, `IBM Plex Sans`, `Source Serif 4`) plus `Cascadia Code / Consolas`, `System Monospace`, and `Georgia` — with configurable font size (`12–22 px`), line height (`1.4–2.0`), separate preview font, and ligature toggle.
- **Zero-Flash Persistence & Quick Switching:** Persisted to `settings.json` (`0600`) in Go with a synchronous `localStorage` startup cache; switchable via **Preferences (`Ctrl+,`)**, the Status Bar pill, or the Command Palette (`Ctrl+Shift+P` → `>Theme` / `>Font`).
- **Clean Vector Workspace Chrome:** Crisp inline SVG icons throughout (`Icon.svelte`), calm `48px` Activity Rail, refined Tab Bar and Status Bar, airy Welcome screen, and subtle `1px` split resizers.

### Editor & Live Preview (Milestone 1)
- **Lightweight Native Desktop App:** Powered by Wails v2 + Windows Edge WebView2 (~24 MB `.exe`, zero CGO on Windows).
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

### Git Workflows, Diffs, Team Workspaces & Reviews (Milestone 3)
- **Git Core (Local `git` CLI via `os/exec`, Zero CGO):** Status overview (`--porcelain=v2`), stage/unstage single files or all changes, discard edits, commit (`Ctrl+Enter`), pull/push (with ahead/behind indicators and automatic `-u`), branch switching & creation, and commit history — reusing your OS Credential Manager, SSH keys, and GPG signing automatically.
- **Side-by-Side Diff Viewer (`@codemirror/merge`):** Click any changed file in the Git panel (or run `Git: Diff Active File`) to inspect side-by-side diffs with Lezer syntax highlighting, Working Tree vs. Staged toggle, and inline Stage/Unstage actions.
- **Shared Team Workspaces (`.doceditor/` — No Sync Server):** Commit `.doceditor/config.yaml`, `.doceditor/snippets/`, and `.doceditor/templates/` (e.g. `team-print.css`) straight into Git. Team formatting rules (`tabSize`, `lineWrapping`, `trimTrailingWhitespace`, `insertFinalNewline`) apply live in the editor and on save, and team export defaults/CSS templates flow automatically into HTML & PDF exports.
- **GitHub & GitLab Review Workflows:** Auto-detects HTTPS/SSH remotes (including self-hosted GitLab/GitHub Enterprise), stores Personal Access Tokens privately outside the repo (`0600`), lists and opens Pull/Merge Requests, posts new line comments, and renders **inline review comment threads directly alongside the commented lines in CodeMirror 6** (with gutter badges and jump-to-line navigation).

### Enterprise Licensing, Packaging & Auto-Updater (Milestone 4)
- **Offline Ed25519 License Verification (`internal/license`):** Verifies cryptographically signed `.tnotes-license` files (organization, seat email, seat count, feature flags, expiry) 100% offline using an embedded Ed25519 public key (injectable at build time via `-ldflags` or `TNOTES_LICENSE_PUBLIC_KEY`). Zero phone-home checks.
- **Enterprise License Admin Portal (`cmd/license-server` + PostgreSQL):** Standalone pure-Go web dashboard & REST API backed by PostgreSQL (`pgx/v5/stdlib`, zero CGO) for managing organizations, enforcing transactional seat quotas (`SELECT ... FOR UPDATE`), revoking seats, and exporting signed `.tnotes-license` files. Includes `license-server keygen` and `--memory` local demo mode.
- **Windows NSIS Installer:** Builds a ~11 MB Windows NSIS setup executable (`TNotes-amd64-installer.exe`) directly via `wails build -clean -platform windows/amd64 -nsis` (`nsisType: "multiple"`).
- **SHA-256 Verified Auto-Updater (`internal/updater` & `cmd/release-manifest`):** Checks a JSON release manifest using SemVer comparison, streams the platform binary/installer, and strictly verifies its SHA-256 digest (constant-time comparison, deleting any unverified file on mismatch). Accessible from the Settings modal (`⚙`), Status Bar, and Command Palette.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Desktop Shell** | Wails v2 (Go) — Edge WebView2 (Windows) / WebKit2GTK (Linux) |
| **Frontend** | Bun + TypeScript + Svelte 5 (Runes) + Vite + offline Fontsource `.woff2` fonts |
| **Editor & Diff** | CodeMirror 6 + Lezer language grammars + `@codemirror/merge` |
| **Markdown & Math** | `github.com/yuin/goldmark` + `chroma/v2` (Go) + KaTeX (JS) |
| **File Watching** | `github.com/fsnotify/fsnotify` |
| **Snippets & Notes** | YAML/Markdown + pure-Go SQLite FTS5 (`modernc.org/sqlite`) |
| **Export** | Standalone HTML + Headless Edge/Chromium (`--print-to-pdf`) |
| **Git & Reviews** | Local `git` CLI via `os/exec` + GitHub REST v3 & GitLab REST v4 (`net/http`) |
| **Team Config** | Git-backed `.doceditor/` (`config.yaml`, `snippets/`, `templates/`) |
| **Licensing & Portal** | Go HTTP Admin Portal + PostgreSQL (`pgx/v5`, zero CGO) + offline `crypto/ed25519` |
| **Release & Updates** | Wails NSIS Windows installer (`.exe`) + pure-Go SHA-256 manifest auto-updater |

---

## Project Structure

```text
TNotes/
├── main.go                    # Wails entry point & window configuration
├── wails.json                 # Wails config (Bun frontend build/dev + Windows NSIS metadata)
├── cmd/
│   ├── license-server/        # Enterprise License Admin Dashboard & REST API (PostgreSQL + Ed25519)
│   └── release-manifest/      # SHA-256 release manifest.json generator for Auto-Updater
├── internal/
│   ├── app/                   # Wails bindings, workspace file ops, fsnotify watcher & M1–M4 APIs
│   ├── renderer/              # DocumentEngine interface + Goldmark/Math/Chroma implementation
│   ├── snippets/              # YAML/MD snippet manager + pure-Go SQLite FTS5 code notes store
│   ├── export/                # Standalone HTML bundler (embedded KaTeX) & headless PDF pipeline
│   ├── git/                   # Local git CLI wrapper + GitHub/GitLab PR/MR review API client
│   ├── workspace/             # Shared `.doceditor/` team workspace config, templates & formatting rules
│   ├── license/               # Offline Ed25519 license signing, verification & local store
│   ├── licenseportal/         # PostgreSQL & in-memory seat store + Admin Dashboard HTTP server
│   └── updater/               # SemVer manifest checker & SHA-256 verified artifact downloader
└── frontend/                  # Bun + TypeScript + Svelte 5 + CodeMirror 6
    ├── package.json
    └── src/
        ├── editor/            # CodeMirror 6 setup, Lezer languages, Tab-stop snippets, inline review threads & EditorPane
        ├── preview/           # Live preview pane, KaTeX & data-line scroll sync
        ├── components/        # Icon, Sidebar, NotesPanel, SnippetsPanel, ExportModal, SettingsModal (Appearance/License/Updates), TabBar, CommandPalette, StatusBar
        ├── git/               # GitPanel (Changes, PR/MR Reviews, Team Config) & @codemirror/merge DiffViewer
        ├── stores/            # Svelte 5 reactive workspace store
        └── lib/               # Wails IPC adapter, 14 themes & 10 fonts registry (`appearance.ts`), & shared types
```

---

## Getting Started

### Prerequisites

- **Go** 1.25+
- **Wails CLI v2:** `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Bun** 1.2+
- **Linux / WSLg only (for native Linux builds or `wails dev`):** `libgtk-3-dev` and `libwebkit2gtk-4.0-dev`
- **Windows NSIS installer:** `nsis` (`makensis`)
- **Enterprise License Portal:** PostgreSQL 14+ (or `--memory` flag for local testing)

### Development

```bash
# Run native app with live frontend/backend reload
wails dev
```

### Building & Release Packaging

```bash
# Production Windows binary + NSIS .exe installer (pure Go, CGO_ENABLED=0)
wails build -clean -platform windows/amd64 -nsis

# Production Linux binary
wails build -platform linux/amd64

# Generate SHA-256 release manifest.json for the Auto-Updater
go run ./cmd/release-manifest \
  -version 0.4.0 \
  -windows build/bin/TNotes-amd64-installer.exe \
  -linux build/bin/TNotes \
  -out build/bin/manifest.json
```

Compiled binaries and installers are written to `build/bin/`.

### Running the Enterprise License Portal

```bash
# 1. Generate a production Ed25519 signing key pair
go run ./cmd/license-server keygen

# 2. Start the Admin Dashboard & REST API backed by PostgreSQL
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/tnotes_licenses?sslmode=disable"
export LICENSE_PRIVATE_KEY="<private-key-from-keygen>"
export ADMIN_TOKEN="<your-admin-bearer-token>"
go run ./cmd/license-server -listen :8090

# Or start a local in-memory demo without PostgreSQL:
go run ./cmd/license-server --memory -listen :8090
```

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
| `Ctrl+,` | Open Appearance & Fonts settings |
| `Ctrl+=` / `Ctrl+-` / `Ctrl+0` | Increase / decrease / reset editor font size |
| `Ctrl+P` | Quick Open file |
| `Ctrl+Shift+P` | Open Command Palette (commands, themes & fonts) |
| `Ctrl+S` | Save active file |
| `Ctrl+Shift+S` | Save all open files |
| `Ctrl+Shift+E` | Toggle Workspace Files panel |
| `Ctrl+Shift+G` | Toggle Git, PR/MR Reviews & Team panel |
| `Ctrl+Shift+N` | Toggle Code Notes panel (SQLite FTS5) |
| `Ctrl+Shift+K` | Toggle Snippets panel (YAML/MD) |
| `Ctrl+E` | Open Export modal (HTML / PDF) |
| `Ctrl+B` | Toggle left sidebar |
| `Ctrl+\` | Toggle live preview pane |
| `Ctrl+W` | Close active tab |
| `Ctrl+F` | Find in active document |
| `Esc` | Close active Diff Viewer / modal |
| `Tab` / `Shift+Tab` | Navigate active CodeMirror snippet Tab-stops |

---

## Roadmap

- [x] **Milestone 1 — Writable MVP:** Wails + Bun + Svelte 5 setup, `fsnotify` file tree & tabs, CodeMirror 6 + Lezer, split live preview with Goldmark + KaTeX, bidirectional `data-line` scroll sync, Command Palette
- [x] **Milestone 2 — Code Notes, Snippets & Export:** YAML/MD snippets with CodeMirror Tab-stops, SQLite FTS5 code notes panel, standalone HTML & headless PDF export
- [x] **Milestone 3 — Git Workflows & Team Workspaces:** Git status/stage/commit/branch/push/pull, `@codemirror/merge` side-by-side diff, `.doceditor/` shared workspace config, GitHub & GitLab PR/MR review integration
- [x] **Milestone 4 — Enterprise Licensing & Release:** Go + PostgreSQL license portal, offline Ed25519 license verification, NSIS Windows installer, SHA-256 auto-updater

---

## License

Licensed under the **[Functional Source License, Version 1.1, ALv2 Future License (FSL-1.1-ALv2)](./LICENSE)** (Source-Available):

- Free to inspect, compile, modify, and use for personal, educational, research, and internal non-competing use.
- Competing commercial products or services substituting for TNotes are not permitted.
- Each release automatically converts to **Apache License 2.0** two years after publication.
