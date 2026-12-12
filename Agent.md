# Agent.md — TNotes Engineering & Agent Guide

## 1. Project Overview

**TNotes** is a native, offline-first desktop text editor for technical documentation (Windows-first target, solo-developed, MIT license).
The authoritative product specification and roadmap live in [`Spec.md`](./Spec.md).

Core product goals:
- **Lightweight native desktop app:** Built with Wails v2 (Go) + Windows Edge WebView2 (~15 MB `.exe` instead of Electron).
- **Documentation authoring:** Markdown + LaTeX math (`$...$` / `$$...$$`) at launch, architected to plug in full `.tex` (LaTeX via Tectonic) later.
- **Developer workflow:** Split live preview with line-synced scrolling, CodeMirror 6 with Lezer syntax highlighting, code notes & snippets with SQLite FTS5 full-text search, standalone HTML & PDF export.
- **Git-native collaboration:** Asynchronous teamwork via standard Git branches, diffs, and GitHub/GitLab Pull/Merge Requests — no custom cloud storage or sync server.
- **Enterprise readiness (Milestone 4):** Offline-verifiable Ed25519 license files, standalone Go + PostgreSQL license portal, NSIS Windows installer, and SHA-256 verified auto-updater.

**Current repository status:** All 4 Roadmap Milestones (M1–M4) implemented — Wails v2 + Bun + Svelte 5 + CodeMirror 6 + Goldmark + KaTeX + `fsnotify` file tree & tabs + `data-line` scroll sync + command palette + YAML/MD snippets (CodeMirror Tab-stops) + SQLite FTS5 (`modernc.org/sqlite`) code notes + standalone HTML & headless Edge/Chromium PDF export + local `git` CLI workflows + `@codemirror/merge` side-by-side Diff Viewer + `.doceditor/` shared team workspaces + GitHub/GitLab PR/MR inline reviews + offline Ed25519 enterprise licensing (`internal/license`) + Go/PostgreSQL Enterprise License Admin Portal (`cmd/license-server`, `internal/licenseportal`) + SHA-256 verified Go Auto-Updater (`internal/updater`, `cmd/release-manifest`) + Windows NSIS installer packaging.

---

## 2. Tech Stack

| Layer | Technology | Notes |
| :--- | :--- | :--- |
| **Desktop Shell** | Wails v2 (Go) | Uses Edge WebView2 on Windows (`CGO_ENABLED=0`), WebKit2GTK on Linux. |
| **Frontend** | Bun + TypeScript + Svelte 5 + Vite | Configure `wails.json` to invoke `bun` directly; no Node.js/npm required. |
| **Editor** | CodeMirror 6 + Lezer | Modular editor with built-in Lezer grammars (Markdown, C, Go, JS/TS, Python, Java, Rust, SQL) + `@codemirror/merge` in M3. |
| **Markdown & Math** | `github.com/yuin/goldmark` (Go) + KaTeX (JS) | Goldmark is the single source of truth for HTML preview & export; KaTeX renders math in the WebView. |
| **File Watching** | `github.com/fsnotify/fsnotify` | Drives the live workspace file tree. |
| **Git Integration** | Local `git` CLI via `os/exec` | Uses the developer's existing Windows Credential Manager, SSH keys, and GPG signing. |
| **Search & Notes** | SQLite via `modernc.org/sqlite` | Pure Go (no CGO) with FTS5 full-text search for snippets & code notes. |
| **Export (HTML/PDF)** | Goldmark + Headless Edge/Chromium (`--print-to-pdf`) | Standalone HTML with embedded CSS/KaTeX; PDF rendered with `@media print` / `@page` CSS. |
| **Licensing (M4)** | Go HTTP API + PostgreSQL + `crypto/ed25519` | Desktop app verifies signed license files 100% offline with an embedded public key. |

---

## 3. Non-Negotiable Architecture Rules

1. **Zero CGO for Windows builds (`CGO_ENABLED=0`):**
   - Never introduce Go dependencies that require CGO (do **not** use `mattn/go-sqlite3`, `libgit2`/`git2go`, or C-backed parsers).
   - Windows builds (`wails build -platform windows/amd64`) must succeed without MinGW or a C compiler.
   - Verify pure-Go compatibility regularly with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...`.

2. **Renderer behind a Go interface from Day 1:**
   - Encapsulate all preview and export rendering behind a `DocumentEngine` / renderer interface in `internal/renderer` (e.g., `ToPreviewHTML` / `RenderHTML` and `ToPDF` / `ExportPDF`).
   - Implement Markdown via Goldmark first (`markdown.go`); keep the interface format-agnostic so a future `.tex` backend (`latex.go` driving Tectonic) slots in without changing the UI layer.
   - Inject `data-line="<N>"` attributes into block elements during Goldmark rendering to power synchronized editor/preview scrolling.

3. **Git is the sole collaboration & storage layer:**
   - Do **not** build custom cloud document storage or a sync server.
   - Shared team workspaces are plain Git repositories with a `.doceditor/` directory storing shared snippets, export templates, and formatting rules.
   - Always invoke `git` via `exec.Command("git", args...)` (argument slice, never shell string interpolation).

4. **Strict Go / Frontend boundary:**
   - Keep `internal/app` thin: expose clean Wails-bound methods and delegate domain logic to `internal/{renderer,git,snippets,export,license}`.
   - Frontend calls Go exclusively through Wails-generated TypeScript bindings (never hand-edit generated files under `wailsjs/`).

5. **Keyboard-first design:**
   - Plan and wire a command palette (`Ctrl+P` / `Ctrl+Shift+P`) early so files, snippets, Git branches/actions, and exports are all reachable without a mouse.

6. **Resilient headless browser discovery for PDF export:**
   - Primary target on Windows is `msedge.exe --headless --print-to-pdf`.
   - Do not hardcode a single path — discover available binaries in order (standard Edge path, `EdgeCore/<version>/msedge.exe`, `chrome.exe`, `PATH`, plus an optional user-configured path), because some Windows machines only have EdgeCore/WebView2 or Chrome installed.

---

## 4. Target Repository Layout

When scaffolding in Milestone 1, follow the monorepo layout from `Spec.md`:

```text
TNotes/
├── main.go                    # Wails entry point & window configuration
├── wails.json                 # Wails config ("frontend:install": "bun install", "frontend:build": "bun run build")
├── go.mod / go.sum            # Pure-Go module definitions
├── internal/
│   ├── app/                   # Thin Wails bindings layer exposed to frontend
│   ├── renderer/              # DocumentEngine interface + implementations
│   │   ├── renderer.go        # Interface: RenderHTML / ToPreviewHTML, ExportPDF / ToPDF
│   │   └── markdown.go        # Goldmark implementation (+ data-line injection; later: latex.go)
│   ├── git/                   # Safe wrapper around local git CLI (status, diff, branch, stage, commit, pull/push)
│   ├── snippets/              # YAML/Markdown snippet loader + SQLite FTS5 index for code notes
│   ├── export/                # Standalone HTML bundler & headless PDF template pipeline
│   └── license/               # Offline Ed25519 license signature & feature-flag verification
└── frontend/                  # Bun + TypeScript + Svelte 5 + Vite + CodeMirror 6
    ├── package.json
    ├── vite.config.ts
    └── src/
        ├── editor/            # CodeMirror 6 setup, Lezer languages, snippet Tab-stops, keybindings
        ├── preview/           # Live preview pane, KaTeX math rendering, data-line scroll sync
        ├── git/               # Branch switcher, status/commit panel, @codemirror/merge diff viewer
        └── stores/            # Svelte 5 reactive UI state (tabs, active workspace, command palette)
```

---

## 5. Development Environment & Commands

### Verified Local Tooling (WSL2 Ubuntu 22.04 on Windows)
- **Installed & ready:**
  - Go `1.26.6` (`linux/amd64`), plus `gopls`, `golangci-lint` (`2.13.2`), `gofumpt`, `dlv`, `gotestsum`, `govulncheck`
  - Wails CLI `v2.17.2` (`/home/emilia/go/bin/wails`)
  - Bun `1.4.5` (`/home/emilia/.bun/bin/bun`, `bunx`)
  - Git `2.34.1` (WSL `/usr/bin/git`) & Windows Git (`C:\Program Files\Git\cmd\git.exe`)
  - `gcc` (`build-essential`), `pkg-config`, `gtk+-3.0` (`3.24.33`), `webkit2gtk-4.0` (`2.50.4`)
  - `makensis` (`v3.08-2`) & `psql` (`14.25`)
  - Windows host: WebView2 Runtime (`158.0.4370.61`), `EdgeCore/158.0.4370.61/msedge.exe`, `Google/Chrome/Application/chrome.exe`

### `wails.json` Bun Configuration
Always configure Wails to use Bun (Node/npm is intentionally omitted):

```json
{
  "$schema": "https://wails.io/schemas/config.v2.json",
  "name": "TNotes",
  "outputfilename": "TNotes",
  "frontend:install": "bun install",
  "frontend:build": "bun run build",
  "frontend:dev:watcher": "bun run dev",
  "frontend:dev:serverUrl": "auto"
}
```

### Standard Workflows (Once Scaffolded)
- **Cross-compile Windows binary from WSL2 (no GTK/WebKit or MinGW required):**
  ```bash
  wails build -platform windows/amd64
  ```
- **Build Windows NSIS installer (Milestone 4, requires `nsis`):**
  ```bash
  wails build -platform windows/amd64 -nsis
  ```
- **Run live dev mode on WSLg (requires `libgtk-3-dev` + `libwebkit2gtk-4.0-dev`):**
  ```bash
  wails dev
  ```
- **Go verification & checks:**
  ```bash
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
  go test ./...
  go vet ./...
  golangci-lint run
  ```
- **Frontend verification (`frontend/`):**
  ```bash
  bun install
  bun run build
  bunx svelte-check
  ```

> **WSL2 Note:** Because this workspace lives under `/mnt/c/...` (9P filesystem), file watching (`fsnotify`, Vite HMR) and `bun install` may be slower or require polling in WSL2. Always test native Windows filesystem behavior when verifying file-tree watching and Git performance.

---

## 6. Coding & Security Conventions

### Go Backend
- Use idiomatic Go formatted with `gofumpt` / `gofmt`; pass `go vet` and `golangci-lint`.
- Wrap errors with context (`fmt.Errorf("git status: %w", err)`).
- Keep all external process calls (`git`, headless browser) timeout-bounded with `exec.CommandContext` and argument slices (never `sh -c` / `cmd /C` with interpolated user strings).
- Write table-driven unit tests for:
  - Goldmark rendering and `data-line` attribute injection
  - SQLite FTS5 indexing, tagging, and query edge cases (using temp/in-memory DBs)
  - Git porcelain output parsing (`git status --porcelain=v2`, diffs, branches)
  - Ed25519 license parsing, expiry checks, and tamper rejection

### Frontend (Svelte 5 + TypeScript + CodeMirror 6)
- Use **Svelte 5 runes** (`$state`, `$derived`, `$effect`, `$props`) exclusively — do not use legacy Svelte 4 `$:` reactivity or `export let`.
- Enable strict TypeScript (`"strict": true`).
- Debounce `RenderMarkdown` / preview IPC calls (~50 ms) and avoid blocking the editor main thread.
- Keep CodeMirror 6 extensions composable and cleanly separated (`frontend/src/editor/`).
- Treat rendered Markdown as potentially untrusted when opening third-party repositories: prevent XSS (disable unsafe raw HTML by default or sanitize HTML before injecting into the preview pane).

### Security & Offline Guarantees
- License validation must work completely offline using an embedded Ed25519 public key — never require phone-home checks at startup.
- Auto-updater (M4) must verify release SHA-256 checksums before replacing binaries.

---

## 7. Milestones & Agent Workflow

Work strictly milestone-by-milestone per [`Spec.md`](./Spec.md):
- **Milestone 1 (MVP):** Wails + Bun + Svelte 5 scaffold, `fsnotify` file tree & tabs, CodeMirror 6 + Lezer, split live preview (Goldmark IPC ~50 ms debounce + KaTeX), `data-line` scroll sync.
- **Milestone 2 (Knowledge & Export):** `.yaml`/`.md` snippet system wired to CodeMirror Tab-stops, code notes side panel with tags & SQLite FTS5, standalone HTML export, Headless Edge/Chromium PDF export with `@page` CSS.
- **Milestone 3 (Git & Teams):** Git status/stage/commit/pull/push/branch, side-by-side diff (`@codemirror/merge`), `.doceditor/` shared team workspace config, GitHub/GitLab API PR/MR & inline review comments.
- **Milestone 4 (Enterprise & Release):** Go + PostgreSQL license admin portal, offline Ed25519 license verification, NSIS `.exe` installer, SHA-256 verified Go auto-updater.

When working on tasks:
1. Check `Spec.md` before adding dependencies or deviating from planned interfaces.
2. Confirm `CGO_ENABLED=0` compatibility for any new Go dependency before adding it to `go.mod`.
3. Update `Agent.md` whenever build commands, directory structure, or architectural conventions change.
