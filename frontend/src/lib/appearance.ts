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

const MONO_FALLBACK = 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace';
const SANS_FALLBACK = "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif";
const SERIF_FALLBACK = "Georgia, Cambria, 'Times New Roman', serif";

export const FONT_PRESETS: FontPreset[] = [
  { id: 'jetbrains-mono', name: 'JetBrains Mono', category: 'mono', description: 'Crisp developer monospace with tall x-height & ligatures', family: `'JetBrains Mono', ${MONO_FALLBACK}`, bundled: true, ligatures: true },
  { id: 'fira-code', name: 'Fira Code', category: 'mono', description: 'Popular geometric monospace built for clean code ligatures', family: `'Fira Code', ${MONO_FALLBACK}`, bundled: true, ligatures: true },
  { id: 'ibm-plex-mono', name: 'IBM Plex Mono', category: 'mono', description: 'Refined editorial technical monospace', family: `'IBM Plex Mono', ${MONO_FALLBACK}`, bundled: true },
  { id: 'source-code-pro', name: 'Source Code Pro', category: 'mono', description: 'Balanced, calm Adobe monospace for long writing sessions', family: `'Source Code Pro', ${MONO_FALLBACK}`, bundled: true },
  { id: 'cascadia-code', name: 'Cascadia Code / Consolas', category: 'mono', description: 'Native Windows Terminal & VS Code monospace stack', family: "'Cascadia Code', 'Cascadia Mono', 'Consolas', ui-monospace, monospace", bundled: false, ligatures: true },
  { id: 'system-mono', name: 'System Monospace', category: 'mono', description: 'Native OS monospace font', family: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', monospace`, bundled: false },
  { id: 'inter', name: 'Inter', category: 'sans', description: 'Clean, legible modern sans-serif for prose & docs', family: `'Inter', ${SANS_FALLBACK}`, bundled: true },
  { id: 'ibm-plex-sans', name: 'IBM Plex Sans', category: 'sans', description: 'Humanist technical sans-serif with crisp hierarchy', family: `'IBM Plex Sans', ${SANS_FALLBACK}`, bundled: true },
  { id: 'source-serif', name: 'Source Serif 4', category: 'serif', description: 'Warm book-style editorial serif for focused writing', family: `'Source Serif 4', ${SERIF_FALLBACK}`, bundled: true },
  { id: 'georgia', name: 'Georgia (Classic Serif)', category: 'serif', description: 'Timeless native screen serif', family: "Georgia, Cambria, 'Times New Roman', Times, serif", bundled: false },
];

type PaletteTuple = [
  id: string,
  name: string,
  kind: 'dark' | 'light',
  description: string,
  // [rail, app, sidebar, panel, editor, preview, elevated, input, code, codeHeader]
  bg: [string, string, string, string, string, string, string, string, string, string],
  // [borderSubtle, borderStrong]
  border: [string, string],
  // [primary, heading, secondary, muted, onAccent]
  text: [string, string, string, string, string],
  // [accent, accentHover, dirty, success, danger, warning]
  ui: [string, string, string, string, string, string],
  // [keyword, type, string, number, func, comment, operator, tag, attr, h1, h2, h3, link, code]
  syn: [string, string, string, string, string, string, string, string, string, string, string, string, string, string],
];

function hexAlpha(hex: string, alpha: number): string {
  const n = Number.parseInt(hex.slice(1), 16);
  return `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, ${alpha})`;
}

function buildTheme([id, name, kind, description, bg, border, text, ui, syn]: PaletteTuple): ThemePreset {
  const isDark = kind === 'dark';
  const accentSoft = hexAlpha(ui[0], isDark ? 0.16 : 0.11);
  const accentBorder = hexAlpha(ui[0], isDark ? 0.4 : 0.35);

  return {
    id,
    name,
    kind,
    description,
    swatches: [bg[4], bg[2], ui[0], syn[0], syn[2]],
    vars: {
      '--bg-rail': bg[0],
      '--bg-app': bg[1],
      '--bg-sidebar': bg[2],
      '--bg-panel': bg[3],
      '--bg-editor': bg[4],
      '--bg-preview': bg[5],
      '--bg-elevated': bg[6],
      '--bg-input': bg[7],
      '--bg-code': bg[8],
      '--bg-code-header': bg[9],
      '--bg-hover': isDark ? 'rgba(255, 255, 255, 0.055)' : 'rgba(15, 23, 42, 0.055)',
      '--bg-active': accentSoft,
      '--bg-stripe': isDark ? 'rgba(255, 255, 255, 0.022)' : 'rgba(15, 23, 42, 0.025)',
      '--bg-inline-code': isDark ? 'rgba(148, 163, 184, 0.14)' : 'rgba(15, 23, 42, 0.065)',
      '--border-subtle': border[0],
      '--border-strong': border[1],
      '--text-primary': text[0],
      '--text-heading': text[1],
      '--text-secondary': text[2],
      '--text-muted': text[3],
      '--text-on-accent': text[4],
      '--accent': ui[0],
      '--accent-hover': ui[1],
      '--accent-soft': accentSoft,
      '--accent-border': accentBorder,
      '--dirty': ui[2],
      '--success': ui[3],
      '--success-soft': isDark ? 'rgba(52, 211, 153, 0.14)' : 'rgba(22, 163, 74, 0.12)',
      '--danger': ui[4],
      '--danger-soft': isDark ? 'rgba(248, 113, 113, 0.15)' : 'rgba(220, 38, 38, 0.11)',
      '--warning': ui[5],
      '--warning-soft': isDark ? 'rgba(251, 146, 60, 0.14)' : 'rgba(234, 88, 12, 0.11)',
      '--scrollbar-thumb': isDark ? 'rgba(148, 163, 184, 0.25)' : 'rgba(15, 23, 42, 0.18)',
      '--scrollbar-thumb-hover': isDark ? 'rgba(148, 163, 184, 0.45)' : 'rgba(15, 23, 42, 0.34)',
      '--backdrop-bg': isDark ? 'rgba(5, 8, 15, 0.62)' : 'rgba(15, 23, 42, 0.32)',
      '--shadow-modal': isDark
        ? '0 24px 64px rgba(0, 0, 0, 0.52), 0 0 0 1px rgba(255, 255, 255, 0.04)'
        : '0 20px 50px rgba(15, 23, 42, 0.16), 0 2px 8px rgba(15, 23, 42, 0.08)',
      '--shadow-card': isDark ? '0 1px 2px rgba(0, 0, 0, 0.24)' : '0 1px 3px rgba(15, 23, 42, 0.06)',
      '--cm-selection': accentSoft,
      '--cm-active-line': isDark ? 'rgba(255, 255, 255, 0.035)' : 'rgba(15, 23, 42, 0.035)',
      '--cm-gutter': text[3],
      '--cm-gutter-active': text[0],
      '--cm-match-bracket': accentSoft,
      '--cm-search-match': isDark ? 'rgba(251, 191, 36, 0.24)' : 'rgba(234, 179, 8, 0.28)',
      '--cm-search-selected': accentSoft,
      '--syn-keyword': syn[0],
      '--syn-type': syn[1],
      '--syn-string': syn[2],
      '--syn-number': syn[3],
      '--syn-func': syn[4],
      '--syn-var': text[0],
      '--syn-comment': syn[5],
      '--syn-operator': syn[6],
      '--syn-tag': syn[7],
      '--syn-attr': syn[8],
      '--syn-heading1': syn[9],
      '--syn-heading2': syn[10],
      '--syn-heading3': syn[11],
      '--syn-link': syn[12],
      '--syn-code': syn[13],
    },
  };
}

const RAW_THEMES: PaletteTuple[] = [
  // --- DARK THEMES ---
  [
    'midnight', 'TNotes Midnight', 'dark', 'Calm slate-indigo crafted for focused technical writing',
    ['#0b0e14', '#0e1118', '#121620', '#161b26', '#0f121a', '#11151e', '#1b2231', '#0c0f16', '#0b0e15', '#141925'],
    ['#1e2536', '#2c3549'],
    ['#e2e8f0', '#f8fafc', '#94a3b8', '#64748b', '#072338'],
    ['#38bdf8', '#7dd3fc', '#fbbf24', '#34d399', '#f87171', '#fb923c'],
    ['#c084fc', '#f472b6', '#86efac', '#fbbf24', '#60a5fa', '#64748b', '#94a3b8', '#f87171', '#fbbf24', '#93c5fd', '#a5b4fc', '#c4b5fd', '#38bdf8', '#7dd3fc'],
  ],
  [
    'catppuccin-mocha', 'Catppuccin Mocha', 'dark', 'Soothing pastel dark palette with gentle contrast',
    ['#11111b', '#181825', '#181825', '#1e1e2e', '#1e1e2e', '#1b1b29', '#26263a', '#14141f', '#151521', '#1d1d2e'],
    ['#2a2a3e', '#3b3b54'],
    ['#cdd6f4', '#f5e0dc', '#a6adc8', '#6c7086', '#11111b'],
    ['#cba6f7', '#dcc2fb', '#f9e2af', '#a6e3a1', '#f38ba8', '#fab387'],
    ['#cba6f7', '#f9e2af', '#a6e3a1', '#fab387', '#89b4fa', '#6c7086', '#94e2d5', '#f38ba8', '#f9e2af', '#89b4fa', '#cba6f7', '#94e2d5', '#89dceb', '#94e2d5'],
  ],
  [
    'tokyo-night', 'Tokyo Night', 'dark', 'Deep twilight indigo with vivid electric blues and violets',
    ['#13141c', '#16161e', '#16161e', '#1d1f2b', '#1a1b26', '#181924', '#24283b', '#14151e', '#14151f', '#1d2030'],
    ['#24283b', '#363c56'],
    ['#c0caf5', '#e0e7ff', '#9aa5ce', '#565f89', '#15161e'],
    ['#7aa2f7', '#9bb8fa', '#e0af68', '#9ece6a', '#f7768e', '#ff9e64'],
    ['#bb9af7', '#2ac3de', '#9ece6a', '#ff9e64', '#7aa2f7', '#565f89', '#89ddff', '#f7768e', '#e0af68', '#7aa2f7', '#bb9af7', '#7dcfff', '#73daca', '#7dcfff'],
  ],
  [
    'one-dark', 'One Dark Pro', 'dark', 'Iconic balanced Atom & VS Code charcoal theme',
    ['#1c1f24', '#21252b', '#21252b', '#282c34', '#282c34', '#252931', '#2f343f', '#1d2026', '#1e2229', '#272b34'],
    ['#303642', '#3e4451'],
    ['#abb2bf', '#e6ebf5', '#8e96a5', '#636d83', '#181a1f'],
    ['#61afef', '#82c2f5', '#e5c07b', '#98c379', '#e06c75', '#d19a66'],
    ['#c678dd', '#e5c07b', '#98c379', '#d19a66', '#61afef', '#5c6370', '#56b6c2', '#e06c75', '#d19a66', '#61afef', '#c678dd', '#56b6c2', '#61afef', '#56b6c2'],
  ],
  [
    'nord', 'Nord', 'dark', 'Arctic bluish slate designed for zero eye strain',
    ['#242933', '#292e39', '#292e39', '#2e3440', '#2e3440', '#2b303b', '#3b4252', '#252a34', '#252a34', '#323846'],
    ['#384050', '#4c566a'],
    ['#d8dee9', '#eceff4', '#aeb7c7', '#7b88a1', '#1f252e'],
    ['#88c0d0', '#9ed0de', '#ebcb8b', '#a3be8c', '#bf616a', '#d08770'],
    ['#81a1c1', '#8fbcbb', '#a3be8c', '#b48ead', '#88c0d0', '#616e88', '#81a1c1', '#81a1c1', '#8fbcbb', '#88c0d0', '#81a1c1', '#8fbcbb', '#88c0d0', '#8fbcbb'],
  ],
  [
    'dracula', 'Dracula', 'dark', 'Vibrant classic dark palette with purple & cyan highlights',
    ['#1b1c26', '#21222c', '#21222c', '#282a36', '#282a36', '#242631', '#313444', '#1d1e27', '#1e1f29', '#2a2c3a'],
    ['#343746', '#44475a'],
    ['#f8f8f2', '#ffffff', '#bfc4db', '#6272a4', '#191a21'],
    ['#bd93f9', '#d2b4fc', '#f1fa8c', '#50fa7b', '#ff5555', '#ffb86c'],
    ['#ff79c6', '#8be9fd', '#f1fa8c', '#bd93f9', '#50fa7b', '#6272a4', '#ff79c6', '#ff79c6', '#50fa7b', '#bd93f9', '#8be9fd', '#ff79c6', '#8be9fd', '#8be9fd'],
  ],
  [
    'gruvbox-dark', 'Gruvbox Dark', 'dark', 'Warm retro groove with amber, sage & terracotta tones',
    ['#191b1c', '#1d2021', '#202020', '#282828', '#282828', '#242424', '#32302f', '#1d2021', '#1d2021', '#2c2a29'],
    ['#3c3836', '#504945'],
    ['#ebdbb2', '#fbf1c7', '#d5c4a1', '#928374', '#1d2021'],
    ['#fabd2f', '#fccd5c', '#fe8019', '#b8bb26', '#fb4934', '#fe8019'],
    ['#fb4934', '#fabd2f', '#b8bb26', '#d3869b', '#8ec07c', '#928374', '#fe8019', '#fb4934', '#fabd2f', '#fabd2f', '#83a598', '#8ec07c', '#83a598', '#8ec07c'],
  ],
  [
    'github-dark', 'GitHub Dark', 'dark', 'Crisp high-clarity GitHub Dark Default interface',
    ['#090c10', '#0d1117', '#131820', '#161b22', '#0d1117', '#0f141b', '#1c2128', '#0b0f14', '#0b0e14', '#161b22'],
    ['#21262d', '#30363d'],
    ['#e6edf3', '#ffffff', '#8b949e', '#6e7681', '#09192b'],
    ['#58a6ff', '#79c0ff', '#d29922', '#3fb950', '#f85149', '#db6d28'],
    ['#ff7b72', '#ffa657', '#a5d6ff', '#79c0ff', '#d2a8ff', '#8b949e', '#ff7b72', '#7ee787', '#79c0ff', '#79c0ff', '#d2a8ff', '#a5d6ff', '#58a6ff', '#79c0ff'],
  ],
  [
    'solarized-dark', 'Solarized Dark', 'dark', 'Precision low-contrast teal palette by Ethan Schoonover',
    ['#001e26', '#00242e', '#042c37', '#073642', '#002b36', '#022f3b', '#0c3f4d', '#00222b', '#00212b', '#073642'],
    ['#0d3b47', '#1c5160'],
    ['#93a1a1', '#eee8d5', '#839496', '#586e75', '#002b36'],
    ['#2aa198', '#3cc0b6', '#b58900', '#859900', '#dc322f', '#cb4b16'],
    ['#859900', '#b58900', '#2aa198', '#d33682', '#268bd2', '#586e75', '#859900', '#268bd2', '#b58900', '#268bd2', '#2aa198', '#b58900', '#268bd2', '#2aa198'],
  ],
  // --- LIGHT THEMES ---
  [
    'github-light', 'GitHub Light', 'light', 'Clean, airy white workspace for bright daylight clarity',
    ['#f0f3f6', '#f6f8fa', '#f6f8fa', '#ffffff', '#ffffff', '#fcfcfd', '#ffffff', '#f6f8fa', '#f6f8fa', '#eef2f6'],
    ['#e5e9ef', '#d0d7de'],
    ['#1f2328', '#0f172a', '#57606a', '#6e7781', '#ffffff'],
    ['#0969da', '#0550ae', '#b45309', '#1a7f37', '#cf222e', '#bc4c00'],
    ['#cf222e', '#953800', '#0a3069', '#0550ae', '#8250df', '#6e7781', '#cf222e', '#116329', '#0550ae', '#0969da', '#6639ba', '#0550ae', '#0969da', '#0550ae'],
  ],
  [
    'catppuccin-latte', 'Catppuccin Latte', 'light', 'Soft, glare-free cool cream light palette',
    ['#dce0e8', '#e6e9ef', '#e6e9ef', '#eff1f5', '#eff1f5', '#f3f5f8', '#ffffff', '#e6e9ef', '#e6e9ef', '#dce0e8'],
    ['#d5d9e2', '#bcc0cc'],
    ['#4c4f69', '#303347', '#5c5f77', '#7c7f93', '#ffffff'],
    ['#8839ef', '#7226d9', '#df8e1d', '#40a02b', '#d20f39', '#fe640b'],
    ['#8839ef', '#df8e1d', '#40a02b', '#fe640b', '#1e66f5', '#8c8fa1', '#179299', '#d20f39', '#df8e1d', '#1e66f5', '#8839ef', '#179299', '#04a5e5', '#179299'],
  ],
  [
    'solarized-light', 'Solarized Light', 'light', 'Warm parchment cream for gentle daytime reading',
    ['#e5dfc8', '#eee8d5', '#eee8d5', '#f7f1de', '#fdf6e3', '#faf3df', '#fdf6e3', '#eee8d5', '#f2ecd8', '#e8e1cc'],
    ['#e2dbc4', '#cfc7ad'],
    ['#455a61', '#073642', '#546b73', '#6d8085', '#fdf6e3'],
    ['#268bd2', '#1d72b0', '#9a7300', '#556900', '#c82829', '#b84212'],
    ['#556900', '#8d6700', '#1a7a73', '#b8256f', '#1f76b5', '#74878b', '#556900', '#1f76b5', '#8d6700', '#1f76b5', '#1a7a73', '#8d6700', '#1f76b5', '#1a7a73'],
  ],
  [
    'gruvbox-light', 'Gruvbox Light', 'light', 'Rich warm paper tones with deep espresso ink',
    ['#e6d8ad', '#f2e5bc', '#f2e5bc', '#f9f0cf', '#fbf1c7', '#faf0c6', '#fbf1c7', '#f2e5bc', '#f2e5bc', '#e8dab0'],
    ['#e2d4a8', '#cbbd92'],
    ['#3c3836', '#282828', '#504945', '#7c6f64', '#fbf1c7'],
    ['#076678', '#054f5e', '#b57614', '#79740e', '#9d0006', '#af3a03'],
    ['#9d0006', '#b57614', '#79740e', '#8f3f71', '#427b58', '#928374', '#af3a03', '#9d0006', '#b57614', '#076678', '#427b58', '#b57614', '#076678', '#427b58'],
  ],
  [
    'rose-pine-dawn', 'Rosé Pine Dawn', 'light', 'Serene warm editorial paper with iris & pine accents',
    ['#ece2d8', '#f2e9e1', '#f2e9e1', '#f8f2ec', '#faf4ed', '#fbf6f0', '#fffaf3', '#f2e9e1', '#f2e9e1', '#eae0d6'],
    ['#e6dcd2', '#d2c6ba'],
    ['#575279', '#3d3859', '#797593', '#9893a5', '#faf4ed'],
    ['#907aa9', '#7c6596', '#ea9d34', '#286983', '#b4637a', '#d7827e'],
    ['#286983', '#56949f', '#ea9d34', '#d7827e', '#907aa9', '#9893a5', '#b4637a', '#b4637a', '#56949f', '#907aa9', '#286983', '#b4637a', '#286983', '#286983'],
  ],
];

export const THEME_PRESETS: ThemePreset[] = RAW_THEMES.map(buildTheme);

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
