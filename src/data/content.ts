export const PROJECT = {
  name: 'TNotes',
  version: '0.4.0',
  author: 'fmilleschitz',
  repoUrl: 'https://github.com/fmilleschitz/TNotes',
  issuesUrl: 'https://github.com/fmilleschitz/TNotes/issues',
  licenseUrl: 'https://github.com/fmilleschitz/TNotes/blob/main/LICENSE',
  readmeUrl: 'https://github.com/fmilleschitz/TNotes#readme',
  cloneCmd: 'git clone https://github.com/fmilleschitz/TNotes.git',
};

export const INITIAL_EDITOR_DOC = `# Sync Engine Architecture

> Technical specs stay inside Git, with no
> vendor cloud sitting between you and your files.

## Render Latency Budget

Target IPC round-trip for $N$ concurrent edits:

$$
L = \\tau_{\\text{db}} + \\frac{1}{\\mu - \\lambda} \\le 50\\,\\text{ms}
$$

- [x] Goldmark \`data-line\` scroll sync
- [x] Offline KaTeX (\`$...$\` and \`$$...$$\`)
- [x] Pure-Go SQLite FTS5 code notes

\`\`\`go
type DocumentEngine interface {
    RenderPreview(src []byte) (string, error)
    ExportHTML(doc Document) ([]byte, error)
}
\`\`\`

| Layer | Implementation | Footprint |
| :--- | :--- | :--- |
| Shell | Wails v2 + WebView2 | 11 MB installer |
| Editor | CodeMirror 6 + Lezer | 12 languages |
| Search | SQLite FTS5 (Go) | BM25 ranked |`;

export const MATH_SNIPPET_INSERT = `
## Entropy Check

Shannon entropy $H(X)$ across telemetry packets:

$$
H(X) = -\\sum_{i=1}^{n} P(x_i) \\log_2 P(x_i)
$$`;

export interface DemoCodeNote {
  id: string;
  title: string;
  language: string;
  tags: string[];
  pinned: boolean;
  rank: string;
  code: string;
}

export const DEMO_CODE_NOTES: DemoCodeNote[] = [
  {
    id: 'n1',
    title: 'Transactional seat lock in PostgreSQL',
    language: 'sql',
    tags: ['sql', 'postgres', 'licensing'],
    pinned: true,
    rank: 'BM25 0.98',
    code: `SELECT seat_limit, active_seats\nFROM organizations\nWHERE id = $1\nFOR UPDATE;`,
  },
  {
    id: 'n2',
    title: 'Zero-CGO Windows installer build',
    language: 'bash',
    tags: ['go', 'wails', 'release'],
    pinned: true,
    rank: 'BM25 0.94',
    code: `CGO_ENABLED=0 wails build -clean \\\n  -platform windows/amd64 -nsis`,
  },
  {
    id: 'n3',
    title: 'Offline Ed25519 signature check',
    language: 'go',
    tags: ['go', 'crypto', 'security'],
    pinned: false,
    rank: 'BM25 0.89',
    code: `if !ed25519.Verify(pubKey, payload, sig) {\n    return ErrInvalidLicenseSignature\n}`,
  },
  {
    id: 'n4',
    title: 'KaTeX display matrix template',
    language: 'latex',
    tags: ['katex', 'math', 'docs'],
    pinned: false,
    rank: 'BM25 0.83',
    code: `$$\n\\mathbf{A} = \\begin{pmatrix} a_{11} & a_{12} \\\\ a_{21} & a_{22} \\end{pmatrix}\n$$`,
  },
];

export interface DemoSnippet {
  trigger: string;
  title: string;
  scope: 'workspace' | 'user';
  format: '.yaml' | '.md';
  stops: string[];
}

export const DEMO_SNIPPETS: DemoSnippet[] = [
  {
    trigger: '!adr',
    title: 'Architecture decision record',
    scope: 'workspace',
    format: '.md',
    stops: ['$1 Title', '${2:Accepted}', '$3 Context', '$0'],
  },
  {
    trigger: '!math',
    title: 'Display equation block',
    scope: 'user',
    format: '.yaml',
    stops: ['$1 Formula', '$0'],
  },
  {
    trigger: '!http',
    title: 'HTTP endpoint contract',
    scope: 'workspace',
    format: '.yaml',
    stops: ['${1:POST}', '${2:/api/v1/seats}', '$0'],
  },
];

export interface KeyboardShortcut {
  keys: string[];
  action: string;
  category: 'Navigation' | 'Editing' | 'Panels' | 'Appearance';
}

export const KEYBOARD_SHORTCUTS: KeyboardShortcut[] = [
  { keys: ['Ctrl', 'P'], action: 'Quick open any file in the workspace', category: 'Navigation' },
  { keys: ['Ctrl', 'Shift', 'P'], action: 'Open the command palette for actions, branches, themes, and fonts', category: 'Navigation' },
  { keys: ['Ctrl', ','], action: 'Open color scheme and typography settings', category: 'Appearance' },
  { keys: ['Ctrl', '\\'], action: 'Show or hide the live Markdown preview pane', category: 'Appearance' },
  { keys: ['Ctrl', 'E'], action: 'Export the active document to standalone HTML or PDF', category: 'Editing' },
  { keys: ['Ctrl', 'Shift', 'G'], action: 'Open Git changes, side-by-side diffs, and PR/MR reviews', category: 'Panels' },
  { keys: ['Ctrl', 'Shift', 'N'], action: 'Open the SQLite FTS5 code notes panel', category: 'Panels' },
  { keys: ['Ctrl', 'Shift', 'K'], action: 'Open the YAML and Markdown snippets panel', category: 'Panels' },
  { keys: ['Tab'], action: 'Jump to the next placeholder inside an active snippet', category: 'Editing' },
  { keys: ['Ctrl', '='], action: 'Increase, decrease, or reset editor font size', category: 'Appearance' },
];

export interface BuildTab {
  id: string;
  label: string;
  note: string;
  code: string;
}

export const BUILD_TABS: BuildTab[] = [
  {
    id: 'dev',
    label: 'Run locally',
    note: 'Requires Go 1.25+, Wails CLI v2, and Bun 1.2+. Launches the native window with live reload.',
    code: `git clone https://github.com/fmilleschitz/TNotes.git
cd TNotes
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails dev`,
  },
  {
    id: 'windows',
    label: 'Windows installer',
    note: 'Produces a zero-CGO Windows executable (~23 MB) and NSIS installer (~11 MB) without MinGW.',
    code: `wails build -clean -platform windows/amd64 -nsis

go run ./cmd/release-manifest \\
  -version 0.4.0 \\
  -windows build/bin/TNotes-amd64-installer.exe \\
  -out build/bin/manifest.json`,
  },
  {
    id: 'linux',
    label: 'Linux binary',
    note: 'Builds the native WebKit2GTK binary and runs Go race tests alongside Svelte type checks.',
    code: `wails build -platform linux/amd64

go test -race ./...
cd frontend && bun install && bun run check && bun run build`,
  },
  {
    id: 'enterprise',
    label: 'License portal',
    note: 'Starts the pure-Go seat admin dashboard with Ed25519 offline signing (PostgreSQL or in-memory demo).',
    code: `go run ./cmd/license-server keygen

# Start local in-memory demo (or set DATABASE_URL for PostgreSQL)
go run ./cmd/license-server --memory -listen :8090`,
  },
];

export const TECH_STACK_LAYERS = [
  { layer: 'Desktop shell', tech: 'Wails v2 (Go)', detail: 'Edge WebView2 on Windows, WebKit2GTK on Linux' },
  { layer: 'Interface', tech: 'Bun, TypeScript, Svelte 5', detail: 'Runes reactivity with offline-bundled .woff2 fonts' },
  { layer: 'Editor and diff', tech: 'CodeMirror 6 and Lezer', detail: '12 syntax grammars, Tab-stops, and @codemirror/merge' },
  { layer: 'Rendering', tech: 'Goldmark, Chroma v2, KaTeX', detail: 'Single Go renderer behind a DocumentEngine interface' },
  { layer: 'Code notes', tech: 'modernc.org/sqlite (FTS5)', detail: 'Pure-Go full-text search with BM25 ranking' },
  { layer: 'Git and reviews', tech: 'Local git CLI + REST APIs', detail: 'GitHub v3 and GitLab v4 inline review threads' },
  { layer: 'Export', tech: 'Standalone HTML + Edge PDF', detail: 'Embedded KaTeX fonts and @page print layouts' },
  { layer: 'Distribution', tech: 'Ed25519, PostgreSQL, SHA-256', detail: 'Offline license verification and verified auto-updater' },
];
