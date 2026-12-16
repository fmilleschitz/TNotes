# TNotesWeb

Official showcase website for **[TNotes](https://github.com/fmilleschitz/TNotes)** — a native, offline-first desktop editor for technical documentation.

Built with **Bun**, **Vite 6**, **Svelte 5 (Runes)**, **TypeScript**, **KaTeX**, and offline-bundled Fontsource typography.

## Features Highlighted

- **Interactive TNotes Desktop Preview:** Live editable Markdown + KaTeX split editor with draggable split resizer, `@codemirror/merge` side-by-side Git diff + inline GitHub PR review thread, and interactive SQLite FTS5 code notes search & Tab-stop snippets.
- **14 Curated Color Schemes & 10 Fonts Studio:** Switch live across all 9 dark and 5 light TNotes palettes and preview bundled writing fonts with toggleable code ligatures.
- **Git-Native & `.doceditor/` Team Workspaces:** Interactive walkthrough of local Git workflows, shared team configs, and GitHub/GitLab inline review threads.
- **Architecture, Shortcuts & Quickstart:** Animated Wails v2 IPC bridge diagram, filterable keyboard shortcuts, and 1-click copyable CLI commands.
- **Website Command Palette (`Ctrl+K`):** Navigate sections, switch themes live, copy `git clone`, or open the GitHub repository.

## Development & Build

```bash
# Install dependencies
bun install

# Start local dev server
bun run dev

# Type-check Svelte & TypeScript
bun run check

# Build static production bundle into dist/
bun run build

# Preview production build locally
bun run preview

# Verify deployment diff without pushing
bun run deploy:dry

# Type-check, build, and publish dist/ (+ .nojekyll) to the gh-pages branch
bun run deploy
```

## Git Branch Layout

- `website`: Source code for this showcase website (this directory).
- `gh-pages`: Deployed static output (`dist/` + `.nojekyll`) served via GitHub Pages. Updated via `bun run deploy`.
- `main`: TNotes desktop application (Go / Wails v2).
