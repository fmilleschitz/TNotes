export interface AppearanceSettings {
  themeId: string;
  editorFont: string;
  previewFont: string;
  editorFontSize: number;
  editorLineHeight: number;
  fontLigatures: boolean;
}

export interface ThemePreset {
  id: string;
  name: string;
  kind: 'dark' | 'light';
  description: string;
  /** Miniature preview palette: [editorBg, sidebarBg, accent, syntaxA, syntaxB] */
  swatches: [string, string, string, string, string];
  vars: Record<string, string>;
}

export interface FontPreset {
  id: string;
  name: string;
  category: 'mono' | 'sans' | 'serif';
  description: string;
  family: string;
  bundled: boolean;
  ligatures?: boolean;
}

export const DEFAULT_APPEARANCE: AppearanceSettings = {
  themeId: 'midnight',
  editorFont: 'jetbrains-mono',
  previewFont: 'inter',
  editorFontSize: 14,
  editorLineHeight: 1.7,
  fontLigatures: true,
};

export const FONT_PRESETS: FontPreset[] = [
  {
    id: 'jetbrains-mono',
    name: 'JetBrains Mono',
    category: 'mono',
    description: 'Crisp developer monospace with tall x-height & ligatures',
    family: "'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
    bundled: true,
    ligatures: true,
  },
  {
    id: 'fira-code',
    name: 'Fira Code',
    category: 'mono',
    description: 'Popular geometric monospace built for clean code ligatures',
    family: "'Fira Code', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
    bundled: true,
    ligatures: true,
  },
  {
    id: 'ibm-plex-mono',
    name: 'IBM Plex Mono',
    category: 'mono',
    description: 'Refined editorial technical monospace',
    family: "'IBM Plex Mono', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
    bundled: true,
  },
  {
    id: 'source-code-pro',
    name: 'Source Code Pro',
    category: 'mono',
    description: 'Balanced, calm Adobe monospace for long writing sessions',
    family: "'Source Code Pro', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
    bundled: true,
  },
  {
    id: 'cascadia-code',
    name: 'Cascadia Code / Consolas',
    category: 'mono',
    description: 'Native Windows Terminal & VS Code monospace stack',
    family: "'Cascadia Code', 'Cascadia Mono', 'Consolas', ui-monospace, monospace",
    bundled: false,
    ligatures: true,
  },
  {
    id: 'system-mono',
    name: 'System Monospace',
    category: 'mono',
    description: 'Native OS monospace font',
    family: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', monospace",
    bundled: false,
  },
  {
    id: 'inter',
    name: 'Inter',
    category: 'sans',
    description: 'Clean, legible modern sans-serif for prose & docs',
    family: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    bundled: true,
  },
  {
    id: 'ibm-plex-sans',
    name: 'IBM Plex Sans',
    category: 'sans',
    description: 'Humanist technical sans-serif with crisp hierarchy',
    family: "'IBM Plex Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    bundled: true,
  },
  {
    id: 'source-serif',
    name: 'Source Serif 4',
    category: 'serif',
    description: 'Warm book-style editorial serif for focused writing',
    family: "'Source Serif 4', Georgia, Cambria, 'Times New Roman', serif",
    bundled: true,
  },
  {
    id: 'georgia',
    name: 'Georgia (Classic Serif)',
    category: 'serif',
    description: 'Timeless native screen serif',
    family: "Georgia, Cambria, 'Times New Roman', Times, serif",
    bundled: false,
  },
];

interface ThemeSpec {
  id: string;
  name: string;
  kind: 'dark' | 'light';
  description: string;
  rail: string;
  app: string;
  sidebar: string;
  panel: string;
  editor: string;
  preview: string;
  elevated: string;
  input: string;
  code: string;
  codeHeader: string;
  borderSubtle: string;
  borderStrong: string;
  textPrimary: string;
  textHeading: string;
  textSecondary: string;
  textMuted: string;
  textOnAccent: string;
  accent: string;
  accentHover: string;
  accentSoft: string;
  accentBorder: string;
  dirty: string;
  success: string;
  danger: string;
  warning: string;
  synKeyword: string;
  synType: string;
  synString: string;
  synNumber: string;
  synFunc: string;
  synVar: string;
  synComment: string;
  synOperator: string;
  synTag: string;
  synAttr: string;
  synHeading1: string;
  synHeading2: string;
  synHeading3: string;
  synLink: string;
  synCode: string;
}

function buildTheme(s: ThemeSpec): ThemePreset {
  const isDark = s.kind === 'dark';
  return {
    id: s.id,
    name: s.name,
    kind: s.kind,
    description: s.description,
    swatches: [s.editor, s.sidebar, s.accent, s.synKeyword, s.synString],
    vars: {
      '--bg-rail': s.rail,
      '--bg-app': s.app,
      '--bg-sidebar': s.sidebar,
      '--bg-panel': s.panel,
      '--bg-editor': s.editor,
      '--bg-preview': s.preview,
      '--bg-elevated': s.elevated,
      '--bg-input': s.input,
      '--bg-code': s.code,
      '--bg-code-header': s.codeHeader,
      '--bg-hover': isDark ? 'rgba(255, 255, 255, 0.055)' : 'rgba(15, 23, 42, 0.055)',
      '--bg-active': s.accentSoft,
      '--bg-stripe': isDark ? 'rgba(255, 255, 255, 0.022)' : 'rgba(15, 23, 42, 0.025)',
      '--bg-inline-code': isDark ? 'rgba(148, 163, 184, 0.14)' : 'rgba(15, 23, 42, 0.065)',
      '--border-subtle': s.borderSubtle,
      '--border-strong': s.borderStrong,
      '--text-primary': s.textPrimary,
      '--text-heading': s.textHeading,
      '--text-secondary': s.textSecondary,
      '--text-muted': s.textMuted,
      '--text-on-accent': s.textOnAccent,
      '--accent': s.accent,
      '--accent-hover': s.accentHover,
      '--accent-soft': s.accentSoft,
      '--accent-border': s.accentBorder,
      '--dirty': s.dirty,
      '--success': s.success,
      '--success-soft': isDark ? 'rgba(52, 211, 153, 0.14)' : 'rgba(22, 163, 74, 0.12)',
      '--danger': s.danger,
      '--danger-soft': isDark ? 'rgba(248, 113, 113, 0.15)' : 'rgba(220, 38, 38, 0.11)',
      '--warning': s.warning,
      '--warning-soft': isDark ? 'rgba(251, 146, 60, 0.14)' : 'rgba(234, 88, 12, 0.11)',
      '--scrollbar-thumb': isDark ? 'rgba(148, 163, 184, 0.25)' : 'rgba(15, 23, 42, 0.18)',
      '--scrollbar-thumb-hover': isDark ? 'rgba(148, 163, 184, 0.45)' : 'rgba(15, 23, 42, 0.34)',
      '--backdrop-bg': isDark ? 'rgba(5, 8, 15, 0.62)' : 'rgba(15, 23, 42, 0.32)',
      '--shadow-modal': isDark
        ? '0 24px 64px rgba(0, 0, 0, 0.52), 0 0 0 1px rgba(255, 255, 255, 0.04)'
        : '0 20px 50px rgba(15, 23, 42, 0.16), 0 2px 8px rgba(15, 23, 42, 0.08)',
      '--shadow-card': isDark ? '0 1px 2px rgba(0, 0, 0, 0.24)' : '0 1px 3px rgba(15, 23, 42, 0.06)',
      '--cm-selection': s.accentSoft,
      '--cm-active-line': isDark ? 'rgba(255, 255, 255, 0.035)' : 'rgba(15, 23, 42, 0.035)',
      '--cm-gutter': s.textMuted,
      '--cm-gutter-active': s.textPrimary,
      '--cm-match-bracket': s.accentSoft,
      '--cm-search-match': isDark ? 'rgba(251, 191, 36, 0.24)' : 'rgba(234, 179, 8, 0.28)',
      '--cm-search-selected': s.accentSoft,
      '--syn-keyword': s.synKeyword,
      '--syn-type': s.synType,
      '--syn-string': s.synString,
      '--syn-number': s.synNumber,
      '--syn-func': s.synFunc,
      '--syn-var': s.synVar,
      '--syn-comment': s.synComment,
      '--syn-operator': s.synOperator,
      '--syn-tag': s.synTag,
      '--syn-attr': s.synAttr,
      '--syn-heading1': s.synHeading1,
      '--syn-heading2': s.synHeading2,
      '--syn-heading3': s.synHeading3,
      '--syn-link': s.synLink,
      '--syn-code': s.synCode,
    },
  };
}

export const THEME_PRESETS: ThemePreset[] = [
  buildTheme({
    id: 'midnight',
    name: 'TNotes Midnight',
    kind: 'dark',
    description: 'Calm slate-indigo crafted for focused technical writing',
    rail: '#0b0e14',
    app: '#0e1118',
    sidebar: '#121620',
    panel: '#161b26',
    editor: '#0f121a',
    preview: '#11151e',
    elevated: '#1b2231',
    input: '#0c0f16',
    code: '#0b0e15',
    codeHeader: '#141925',
    borderSubtle: '#1e2536',
    borderStrong: '#2c3549',
    textPrimary: '#e2e8f0',
    textHeading: '#f8fafc',
    textSecondary: '#94a3b8',
    textMuted: '#64748b',
    textOnAccent: '#072338',
    accent: '#38bdf8',
    accentHover: '#7dd3fc',
    accentSoft: 'rgba(56, 189, 248, 0.14)',
    accentBorder: 'rgba(56, 189, 248, 0.36)',
    dirty: '#fbbf24',
    success: '#34d399',
    danger: '#f87171',
    warning: '#fb923c',
    synKeyword: '#c084fc',
    synType: '#f472b6',
    synString: '#86efac',
    synNumber: '#fbbf24',
    synFunc: '#60a5fa',
    synVar: '#e2e8f0',
    synComment: '#64748b',
    synOperator: '#94a3b8',
    synTag: '#f87171',
    synAttr: '#fbbf24',
    synHeading1: '#93c5fd',
    synHeading2: '#a5b4fc',
    synHeading3: '#c4b5fd',
    synLink: '#38bdf8',
    synCode: '#7dd3fc',
  }),
  buildTheme({
    id: 'catppuccin-mocha',
    name: 'Catppuccin Mocha',
    kind: 'dark',
    description: 'Soothing pastel dark palette with gentle contrast',
    rail: '#11111b',
    app: '#181825',
    sidebar: '#181825',
    panel: '#1e1e2e',
    editor: '#1e1e2e',
    preview: '#1b1b29',
    elevated: '#26263a',
    input: '#14141f',
    code: '#151521',
    codeHeader: '#1d1d2e',
    borderSubtle: '#2a2a3e',
    borderStrong: '#3b3b54',
    textPrimary: '#cdd6f4',
    textHeading: '#f5e0dc',
    textSecondary: '#a6adc8',
    textMuted: '#6c7086',
    textOnAccent: '#11111b',
    accent: '#cba6f7',
    accentHover: '#dcc2fb',
    accentSoft: 'rgba(203, 166, 247, 0.16)',
    accentBorder: 'rgba(203, 166, 247, 0.4)',
    dirty: '#f9e2af',
    success: '#a6e3a1',
    danger: '#f38ba8',
    warning: '#fab387',
    synKeyword: '#cba6f7',
    synType: '#f9e2af',
    synString: '#a6e3a1',
    synNumber: '#fab387',
    synFunc: '#89b4fa',
    synVar: '#cdd6f4',
    synComment: '#6c7086',
    synOperator: '#94e2d5',
    synTag: '#f38ba8',
    synAttr: '#f9e2af',
    synHeading1: '#89b4fa',
    synHeading2: '#cba6f7',
    synHeading3: '#94e2d5',
    synLink: '#89dceb',
    synCode: '#94e2d5',
  }),
  buildTheme({
    id: 'tokyo-night',
    name: 'Tokyo Night',
    kind: 'dark',
    description: 'Deep twilight indigo with vivid electric blues and violets',
    rail: '#13141c',
    app: '#16161e',
    sidebar: '#16161e',
    panel: '#1d1f2b',
    editor: '#1a1b26',
    preview: '#181924',
    elevated: '#24283b',
    input: '#14151e',
    code: '#14151f',
    codeHeader: '#1d2030',
    borderSubtle: '#24283b',
    borderStrong: '#363c56',
    textPrimary: '#c0caf5',
    textHeading: '#e0e7ff',
    textSecondary: '#9aa5ce',
    textMuted: '#565f89',
    textOnAccent: '#15161e',
    accent: '#7aa2f7',
    accentHover: '#9bb8fa',
    accentSoft: 'rgba(122, 162, 247, 0.16)',
    accentBorder: 'rgba(122, 162, 247, 0.4)',
    dirty: '#e0af68',
    success: '#9ece6a',
    danger: '#f7768e',
    warning: '#ff9e64',
    synKeyword: '#bb9af7',
    synType: '#2ac3de',
    synString: '#9ece6a',
    synNumber: '#ff9e64',
    synFunc: '#7aa2f7',
    synVar: '#c0caf5',
    synComment: '#565f89',
    synOperator: '#89ddff',
    synTag: '#f7768e',
    synAttr: '#e0af68',
    synHeading1: '#7aa2f7',
    synHeading2: '#bb9af7',
    synHeading3: '#7dcfff',
    synLink: '#73daca',
    synCode: '#7dcfff',
  }),
  buildTheme({
    id: 'one-dark',
    name: 'One Dark Pro',
    kind: 'dark',
    description: 'Iconic balanced Atom & VS Code charcoal theme',
    rail: '#1c1f24',
    app: '#21252b',
    sidebar: '#21252b',
    panel: '#282c34',
    editor: '#282c34',
    preview: '#252931',
    elevated: '#2f343f',
    input: '#1d2026',
    code: '#1e2229',
    codeHeader: '#272b34',
    borderSubtle: '#303642',
    borderStrong: '#3e4451',
    textPrimary: '#abb2bf',
    textHeading: '#e6ebf5',
    textSecondary: '#8e96a5',
    textMuted: '#636d83',
    textOnAccent: '#181a1f',
    accent: '#61afef',
    accentHover: '#82c2f5',
    accentSoft: 'rgba(97, 175, 239, 0.16)',
    accentBorder: 'rgba(97, 175, 239, 0.4)',
    dirty: '#e5c07b',
    success: '#98c379',
    danger: '#e06c75',
    warning: '#d19a66',
    synKeyword: '#c678dd',
    synType: '#e5c07b',
    synString: '#98c379',
    synNumber: '#d19a66',
    synFunc: '#61afef',
    synVar: '#abb2bf',
    synComment: '#5c6370',
    synOperator: '#56b6c2',
    synTag: '#e06c75',
    synAttr: '#d19a66',
    synHeading1: '#61afef',
    synHeading2: '#c678dd',
    synHeading3: '#56b6c2',
    synLink: '#61afef',
    synCode: '#56b6c2',
  }),
  buildTheme({
    id: 'nord',
    name: 'Nord',
    kind: 'dark',
    description: 'Arctic bluish slate designed for zero eye strain',
    rail: '#242933',
    app: '#292e39',
    sidebar: '#292e39',
    panel: '#2e3440',
    editor: '#2e3440',
    preview: '#2b303b',
    elevated: '#3b4252',
    input: '#252a34',
    code: '#252a34',
    codeHeader: '#323846',
    borderSubtle: '#384050',
    borderStrong: '#4c566a',
    textPrimary: '#d8dee9',
    textHeading: '#eceff4',
    textSecondary: '#aeb7c7',
    textMuted: '#7b88a1',
    textOnAccent: '#1f252e',
    accent: '#88c0d0',
    accentHover: '#9ed0de',
    accentSoft: 'rgba(136, 192, 208, 0.16)',
    accentBorder: 'rgba(136, 192, 208, 0.4)',
    dirty: '#ebcb8b',
    success: '#a3be8c',
    danger: '#bf616a',
    warning: '#d08770',
    synKeyword: '#81a1c1',
    synType: '#8fbcbb',
    synString: '#a3be8c',
    synNumber: '#b48ead',
    synFunc: '#88c0d0',
    synVar: '#d8dee9',
    synComment: '#616e88',
    synOperator: '#81a1c1',
    synTag: '#81a1c1',
    synAttr: '#8fbcbb',
    synHeading1: '#88c0d0',
    synHeading2: '#81a1c1',
    synHeading3: '#8fbcbb',
    synLink: '#88c0d0',
    synCode: '#8fbcbb',
  }),
  buildTheme({
    id: 'dracula',
    name: 'Dracula',
    kind: 'dark',
    description: 'Vibrant classic dark palette with purple & cyan highlights',
    rail: '#1b1c26',
    app: '#21222c',
    sidebar: '#21222c',
    panel: '#282a36',
    editor: '#282a36',
    preview: '#242631',
    elevated: '#313444',
    input: '#1d1e27',
    code: '#1e1f29',
    codeHeader: '#2a2c3a',
    borderSubtle: '#343746',
    borderStrong: '#44475a',
    textPrimary: '#f8f8f2',
    textHeading: '#ffffff',
    textSecondary: '#bfc4db',
    textMuted: '#6272a4',
    textOnAccent: '#191a21',
    accent: '#bd93f9',
    accentHover: '#d2b4fc',
    accentSoft: 'rgba(189, 147, 249, 0.17)',
    accentBorder: 'rgba(189, 147, 249, 0.42)',
    dirty: '#f1fa8c',
    success: '#50fa7b',
    danger: '#ff5555',
    warning: '#ffb86c',
    synKeyword: '#ff79c6',
    synType: '#8be9fd',
    synString: '#f1fa8c',
    synNumber: '#bd93f9',
    synFunc: '#50fa7b',
    synVar: '#f8f8f2',
    synComment: '#6272a4',
    synOperator: '#ff79c6',
    synTag: '#ff79c6',
    synAttr: '#50fa7b',
    synHeading1: '#bd93f9',
    synHeading2: '#8be9fd',
    synHeading3: '#ff79c6',
    synLink: '#8be9fd',
    synCode: '#8be9fd',
  }),
  buildTheme({
    id: 'gruvbox-dark',
    name: 'Gruvbox Dark',
    kind: 'dark',
    description: 'Warm retro groove with amber, sage & terracotta tones',
    rail: '#191b1c',
    app: '#1d2021',
    sidebar: '#202020',
    panel: '#282828',
    editor: '#282828',
    preview: '#242424',
    elevated: '#32302f',
    input: '#1d2021',
    code: '#1d2021',
    codeHeader: '#2c2a29',
    borderSubtle: '#3c3836',
    borderStrong: '#504945',
    textPrimary: '#ebdbb2',
    textHeading: '#fbf1c7',
    textSecondary: '#d5c4a1',
    textMuted: '#928374',
    textOnAccent: '#1d2021',
    accent: '#fabd2f',
    accentHover: '#fccd5c',
    accentSoft: 'rgba(250, 189, 47, 0.16)',
    accentBorder: 'rgba(250, 189, 47, 0.42)',
    dirty: '#fe8019',
    success: '#b8bb26',
    danger: '#fb4934',
    warning: '#fe8019',
    synKeyword: '#fb4934',
    synType: '#fabd2f',
    synString: '#b8bb26',
    synNumber: '#d3869b',
    synFunc: '#8ec07c',
    synVar: '#ebdbb2',
    synComment: '#928374',
    synOperator: '#fe8019',
    synTag: '#fb4934',
    synAttr: '#fabd2f',
    synHeading1: '#fabd2f',
    synHeading2: '#83a598',
    synHeading3: '#8ec07c',
    synLink: '#83a598',
    synCode: '#8ec07c',
  }),
  buildTheme({
    id: 'github-dark',
    name: 'GitHub Dark',
    kind: 'dark',
    description: 'Crisp high-clarity GitHub Dark Default interface',
    rail: '#090c10',
    app: '#0d1117',
    sidebar: '#131820',
    panel: '#161b22',
    editor: '#0d1117',
    preview: '#0f141b',
    elevated: '#1c2128',
    input: '#0b0f14',
    code: '#0b0e14',
    codeHeader: '#161b22',
    borderSubtle: '#21262d',
    borderStrong: '#30363d',
    textPrimary: '#e6edf3',
    textHeading: '#ffffff',
    textSecondary: '#8b949e',
    textMuted: '#6e7681',
    textOnAccent: '#09192b',
    accent: '#58a6ff',
    accentHover: '#79c0ff',
    accentSoft: 'rgba(88, 166, 255, 0.15)',
    accentBorder: 'rgba(88, 166, 255, 0.4)',
    dirty: '#d29922',
    success: '#3fb950',
    danger: '#f85149',
    warning: '#db6d28',
    synKeyword: '#ff7b72',
    synType: '#ffa657',
    synString: '#a5d6ff',
    synNumber: '#79c0ff',
    synFunc: '#d2a8ff',
    synVar: '#e6edf3',
    synComment: '#8b949e',
    synOperator: '#ff7b72',
    synTag: '#7ee787',
    synAttr: '#79c0ff',
    synHeading1: '#79c0ff',
    synHeading2: '#d2a8ff',
    synHeading3: '#a5d6ff',
    synLink: '#58a6ff',
    synCode: '#79c0ff',
  }),
  buildTheme({
    id: 'solarized-dark',
    name: 'Solarized Dark',
    kind: 'dark',
    description: 'Precision low-contrast teal palette by Ethan Schoonover',
    rail: '#001e26',
    app: '#00242e',
    sidebar: '#042c37',
    panel: '#073642',
    editor: '#002b36',
    preview: '#022f3b',
    elevated: '#0c3f4d',
    input: '#00222b',
    code: '#00212b',
    codeHeader: '#073642',
    borderSubtle: '#0d3b47',
    borderStrong: '#1c5160',
    textPrimary: '#93a1a1',
    textHeading: '#eee8d5',
    textSecondary: '#839496',
    textMuted: '#586e75',
    textOnAccent: '#002b36',
    accent: '#2aa198',
    accentHover: '#3cc0b6',
    accentSoft: 'rgba(42, 161, 152, 0.18)',
    accentBorder: 'rgba(42, 161, 152, 0.42)',
    dirty: '#b58900',
    success: '#859900',
    danger: '#dc322f',
    warning: '#cb4b16',
    synKeyword: '#859900',
    synType: '#b58900',
    synString: '#2aa198',
    synNumber: '#d33682',
    synFunc: '#268bd2',
    synVar: '#93a1a1',
    synComment: '#586e75',
    synOperator: '#859900',
    synTag: '#268bd2',
    synAttr: '#b58900',
    synHeading1: '#268bd2',
    synHeading2: '#2aa198',
    synHeading3: '#b58900',
    synLink: '#268bd2',
    synCode: '#2aa198',
  }),
  // --- LIGHT THEMES ---
  buildTheme({
    id: 'github-light',
    name: 'GitHub Light',
    kind: 'light',
    description: 'Clean, airy white workspace for bright daylight clarity',
    rail: '#f0f3f6',
    app: '#f6f8fa',
    sidebar: '#f6f8fa',
    panel: '#ffffff',
    editor: '#ffffff',
    preview: '#fcfcfd',
    elevated: '#ffffff',
    input: '#f6f8fa',
    code: '#f6f8fa',
    codeHeader: '#eef2f6',
    borderSubtle: '#e5e9ef',
    borderStrong: '#d0d7de',
    textPrimary: '#1f2328',
    textHeading: '#0f172a',
    textSecondary: '#57606a',
    textMuted: '#6e7781',
    textOnAccent: '#ffffff',
    accent: '#0969da',
    accentHover: '#0550ae',
    accentSoft: 'rgba(9, 105, 218, 0.1)',
    accentBorder: 'rgba(9, 105, 218, 0.34)',
    dirty: '#b45309',
    success: '#1a7f37',
    danger: '#cf222e',
    warning: '#bc4c00',
    synKeyword: '#cf222e',
    synType: '#953800',
    synString: '#0a3069',
    synNumber: '#0550ae',
    synFunc: '#8250df',
    synVar: '#1f2328',
    synComment: '#6e7781',
    synOperator: '#cf222e',
    synTag: '#116329',
    synAttr: '#0550ae',
    synHeading1: '#0969da',
    synHeading2: '#6639ba',
    synHeading3: '#0550ae',
    synLink: '#0969da',
    synCode: '#0550ae',
  }),
  buildTheme({
    id: 'catppuccin-latte',
    name: 'Catppuccin Latte',
    kind: 'light',
    description: 'Soft, glare-free cool cream light palette',
    rail: '#dce0e8',
    app: '#e6e9ef',
    sidebar: '#e6e9ef',
    panel: '#eff1f5',
    editor: '#eff1f5',
    preview: '#f3f5f8',
    elevated: '#ffffff',
    input: '#e6e9ef',
    code: '#e6e9ef',
    codeHeader: '#dce0e8',
    borderSubtle: '#d5d9e2',
    borderStrong: '#bcc0cc',
    textPrimary: '#4c4f69',
    textHeading: '#303347',
    textSecondary: '#5c5f77',
    textMuted: '#7c7f93',
    textOnAccent: '#ffffff',
    accent: '#8839ef',
    accentHover: '#7226d9',
    accentSoft: 'rgba(136, 57, 239, 0.11)',
    accentBorder: 'rgba(136, 57, 239, 0.34)',
    dirty: '#df8e1d',
    success: '#40a02b',
    danger: '#d20f39',
    warning: '#fe640b',
    synKeyword: '#8839ef',
    synType: '#df8e1d',
    synString: '#40a02b',
    synNumber: '#fe640b',
    synFunc: '#1e66f5',
    synVar: '#4c4f69',
    synComment: '#8c8fa1',
    synOperator: '#179299',
    synTag: '#d20f39',
    synAttr: '#df8e1d',
    synHeading1: '#1e66f5',
    synHeading2: '#8839ef',
    synHeading3: '#179299',
    synLink: '#04a5e5',
    synCode: '#179299',
  }),
  buildTheme({
    id: 'solarized-light',
    name: 'Solarized Light',
    kind: 'light',
    description: 'Warm parchment cream for gentle daytime reading',
    rail: '#e5dfc8',
    app: '#eee8d5',
    sidebar: '#eee8d5',
    panel: '#f7f1de',
    editor: '#fdf6e3',
    preview: '#faf3df',
    elevated: '#fdf6e3',
    input: '#eee8d5',
    code: '#f2ecd8',
    codeHeader: '#e8e1cc',
    borderSubtle: '#e2dbc4',
    borderStrong: '#cfc7ad',
    textPrimary: '#455a61',
    textHeading: '#073642',
    textSecondary: '#546b73',
    textMuted: '#6d8085',
    textOnAccent: '#fdf6e3',
    accent: '#268bd2',
    accentHover: '#1d72b0',
    accentSoft: 'rgba(38, 139, 210, 0.12)',
    accentBorder: 'rgba(38, 139, 210, 0.36)',
    dirty: '#9a7300',
    success: '#556900',
    danger: '#c82829',
    warning: '#b84212',
    synKeyword: '#556900',
    synType: '#8d6700',
    synString: '#1a7a73',
    synNumber: '#b8256f',
    synFunc: '#1f76b5',
    synVar: '#455a61',
    synComment: '#74878b',
    synOperator: '#556900',
    synTag: '#1f76b5',
    synAttr: '#8d6700',
    synHeading1: '#1f76b5',
    synHeading2: '#1a7a73',
    synHeading3: '#8d6700',
    synLink: '#1f76b5',
    synCode: '#1a7a73',
  }),
  buildTheme({
    id: 'gruvbox-light',
    name: 'Gruvbox Light',
    kind: 'light',
    description: 'Rich warm paper tones with deep espresso ink',
    rail: '#e6d8ad',
    app: '#f2e5bc',
    sidebar: '#f2e5bc',
    panel: '#f9f0cf',
    editor: '#fbf1c7',
    preview: '#faf0c6',
    elevated: '#fbf1c7',
    input: '#f2e5bc',
    code: '#f2e5bc',
    codeHeader: '#e8dab0',
    borderSubtle: '#e2d4a8',
    borderStrong: '#cbbd92',
    textPrimary: '#3c3836',
    textHeading: '#282828',
    textSecondary: '#504945',
    textMuted: '#7c6f64',
    textOnAccent: '#fbf1c7',
    accent: '#076678',
    accentHover: '#054f5e',
    accentSoft: 'rgba(7, 102, 120, 0.12)',
    accentBorder: 'rgba(7, 102, 120, 0.36)',
    dirty: '#b57614',
    success: '#79740e',
    danger: '#9d0006',
    warning: '#af3a03',
    synKeyword: '#9d0006',
    synType: '#b57614',
    synString: '#79740e',
    synNumber: '#8f3f71',
    synFunc: '#427b58',
    synVar: '#3c3836',
    synComment: '#928374',
    synOperator: '#af3a03',
    synTag: '#9d0006',
    synAttr: '#b57614',
    synHeading1: '#076678',
    synHeading2: '#427b58',
    synHeading3: '#b57614',
    synLink: '#076678',
    synCode: '#427b58',
  }),
  buildTheme({
    id: 'rose-pine-dawn',
    name: 'Rosé Pine Dawn',
    kind: 'light',
    description: 'Serene warm editorial paper with iris & pine accents',
    rail: '#ece2d8',
    app: '#f2e9e1',
    sidebar: '#f2e9e1',
    panel: '#f8f2ec',
    editor: '#faf4ed',
    preview: '#fbf6f0',
    elevated: '#fffaf3',
    input: '#f2e9e1',
    code: '#f2e9e1',
    codeHeader: '#eae0d6',
    borderSubtle: '#e6dcd2',
    borderStrong: '#d2c6ba',
    textPrimary: '#575279',
    textHeading: '#3d3859',
    textSecondary: '#797593',
    textMuted: '#9893a5',
    textOnAccent: '#faf4ed',
    accent: '#907aa9',
    accentHover: '#7c6596',
    accentSoft: 'rgba(144, 122, 169, 0.13)',
    accentBorder: 'rgba(144, 122, 169, 0.36)',
    dirty: '#ea9d34',
    success: '#286983',
    danger: '#b4637a',
    warning: '#d7827e',
    synKeyword: '#286983',
    synType: '#56949f',
    synString: '#ea9d34',
    synNumber: '#d7827e',
    synFunc: '#907aa9',
    synVar: '#575279',
    synComment: '#9893a5',
    synOperator: '#b4637a',
    synTag: '#b4637a',
    synAttr: '#56949f',
    synHeading1: '#907aa9',
    synHeading2: '#286983',
    synHeading3: '#b4637a',
    synLink: '#286983',
    synCode: '#286983',
  }),
];

const LOCAL_STORAGE_KEY = 'tnotes:appearance:v1';

export function getThemePreset(id?: string): ThemePreset {
  return THEME_PRESETS.find((t) => t.id === id) ?? THEME_PRESETS[0];
}

export function getFontPreset(id?: string): FontPreset {
  return FONT_PRESETS.find((f) => f.id === id) ?? FONT_PRESETS[0];
}

export function normalizeAppearance(partial?: Partial<AppearanceSettings> | null): AppearanceSettings {
  const theme = getThemePreset(partial?.themeId);
  const editorFont = getFontPreset(partial?.editorFont || DEFAULT_APPEARANCE.editorFont);
  const previewFont = getFontPreset(partial?.previewFont || DEFAULT_APPEARANCE.previewFont);
  const rawSize = Number(partial?.editorFontSize);
  const editorFontSize = Number.isFinite(rawSize)
    ? Math.max(12, Math.min(22, Math.round(rawSize)))
    : DEFAULT_APPEARANCE.editorFontSize;
  const rawLH = Number(partial?.editorLineHeight);
  const editorLineHeight = Number.isFinite(rawLH)
    ? Math.max(1.4, Math.min(2.0, Math.round(rawLH * 10) / 10))
    : DEFAULT_APPEARANCE.editorLineHeight;
  const fontLigatures =
    typeof partial?.fontLigatures === 'boolean' ? partial.fontLigatures : DEFAULT_APPEARANCE.fontLigatures;

  return {
    themeId: theme.id,
    editorFont: editorFont.id,
    previewFont: previewFont.id,
    editorFontSize,
    editorLineHeight,
    fontLigatures,
  };
}

export function loadCachedAppearance(): AppearanceSettings {
  if (typeof window === 'undefined') return { ...DEFAULT_APPEARANCE };
  try {
    const raw = window.localStorage.getItem(LOCAL_STORAGE_KEY);
    if (!raw) return { ...DEFAULT_APPEARANCE };
    return normalizeAppearance(JSON.parse(raw) as Partial<AppearanceSettings>);
  } catch {
    return { ...DEFAULT_APPEARANCE };
  }
}

export function saveCachedAppearance(settings: AppearanceSettings): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(LOCAL_STORAGE_KEY, JSON.stringify(settings));
  } catch {
    // Ignore storage quota errors
  }
}

/**
 * Applies the selected color scheme, editor/preview fonts, font size, line height,
 * and ligature preference immediately via CSS custom properties on `:root`.
 */
export function applyAppearanceToDocument(settings: AppearanceSettings): ThemePreset {
  const normalized = normalizeAppearance(settings);
  const theme = getThemePreset(normalized.themeId);
  const editorFont = getFontPreset(normalized.editorFont);
  const previewFont = getFontPreset(normalized.previewFont);

  if (typeof document !== 'undefined') {
    const root = document.documentElement;
    root.dataset.theme = theme.id;
    root.dataset.themeKind = theme.kind;
    root.style.colorScheme = theme.kind;

    for (const [key, value] of Object.entries(theme.vars)) {
      root.style.setProperty(key, value);
    }

    root.style.setProperty('--font-editor', editorFont.family);
    root.style.setProperty('--font-preview', previewFont.family);
    root.style.setProperty('--editor-font-size', `${normalized.editorFontSize}px`);
    root.style.setProperty('--editor-line-height', String(normalized.editorLineHeight));
    root.style.setProperty(
      '--editor-font-ligatures',
      normalized.fontLigatures ? '"calt" 1, "liga" 1' : '"calt" 0, "liga" 0'
    );
  }

  return theme;
}
