import {
  EditorState,
  type Extension,
  type StateEffect,
  Compartment,
} from '@codemirror/state';
import {
  EditorView,
  keymap,
  lineNumbers,
  highlightActiveLine,
  highlightActiveLineGutter,
  drawSelection,
  dropCursor,
  rectangularSelection,
  crosshairCursor,
} from '@codemirror/view';
import {
  defaultKeymap,
  history,
  historyKeymap,
  indentWithTab,
} from '@codemirror/commands';
import {
  LanguageDescription,
  HighlightStyle,
  syntaxHighlighting,
  indentOnInput,
  indentUnit,
  bracketMatching,
  foldGutter,
  foldKeymap,
} from '@codemirror/language';
import { searchKeymap, highlightSelectionMatches } from '@codemirror/search';
import {
  autocompletion,
  completionKeymap,
  closeBrackets,
  closeBracketsKeymap,
  nextSnippetField,
  prevSnippetField,
} from '@codemirror/autocomplete';
import { tags } from '@lezer/highlight';
import { markdown, markdownLanguage } from '@codemirror/lang-markdown';
import type { CursorMetrics, FormattingRules, Snippet } from '../lib/types';
import { createSnippetCompletionSource } from './snippets';
import { reviewCommentsExtension } from './reviewComments';

// Shared Compartments allow live reconfiguration of formatting rules, theme & lazy language grammars.
export const languageCompartment = new Compartment();
export const tabSizeCompartment = new Compartment();
export const indentUnitCompartment = new Compartment();
export const lineWrapCompartment = new Compartment();
export const themeCompartment = new Compartment();

/**
 * Lazy-loaded Lezer language registry for Markdown fenced code blocks and standalone code files (OPT-06.1).
 * Grammars are code-split into separate async chunks and fetched only when a language is opened or fenced.
 */
export const codeLanguageDescriptions: LanguageDescription[] = [
  LanguageDescription.of({
    name: 'Go',
    alias: ['go', 'golang'],
    extensions: ['go'],
    load: () => import('@codemirror/lang-go').then((m) => m.go()),
  }),
  LanguageDescription.of({
    name: 'JavaScript',
    alias: ['js', 'javascript', 'jsx', 'mjs', 'cjs'],
    extensions: ['js', 'jsx', 'mjs', 'cjs'],
    load: () => import('@codemirror/lang-javascript').then((m) => m.javascript({ jsx: true })),
  }),
  LanguageDescription.of({
    name: 'TypeScript',
    alias: ['ts', 'typescript', 'tsx', 'mts'],
    extensions: ['ts', 'tsx', 'mts'],
    load: () => import('@codemirror/lang-javascript').then((m) => m.javascript({ typescript: true, jsx: true })),
  }),
  LanguageDescription.of({
    name: 'Python',
    alias: ['py', 'python', 'python3'],
    extensions: ['py'],
    load: () => import('@codemirror/lang-python').then((m) => m.python()),
  }),
  LanguageDescription.of({
    name: 'Rust',
    alias: ['rs', 'rust'],
    extensions: ['rs'],
    load: () => import('@codemirror/lang-rust').then((m) => m.rust()),
  }),
  LanguageDescription.of({
    name: 'Java',
    alias: ['java'],
    extensions: ['java'],
    load: () => import('@codemirror/lang-java').then((m) => m.java()),
  }),
  LanguageDescription.of({
    name: 'C/C++',
    alias: ['c', 'h', 'cpp', 'c++', 'cc', 'cxx', 'hpp'],
    extensions: ['c', 'h', 'cpp', 'cc', 'cxx', 'hpp'],
    load: () => import('@codemirror/lang-cpp').then((m) => m.cpp()),
  }),
  LanguageDescription.of({
    name: 'SQL',
    alias: ['sql', 'sqlite', 'postgres', 'postgresql', 'mysql'],
    extensions: ['sql'],
    load: () => import('@codemirror/lang-sql').then((m) => m.sql()),
  }),
  LanguageDescription.of({
    name: 'JSON',
    alias: ['json', 'jsonc'],
    extensions: ['json'],
    load: () => import('@codemirror/lang-json').then((m) => m.json()),
  }),
  LanguageDescription.of({
    name: 'HTML',
    alias: ['html', 'htm', 'xml', 'svg', 'svelte'],
    extensions: ['html', 'htm', 'xml', 'svg', 'svelte'],
    load: () => import('@codemirror/lang-html').then((m) => m.html()),
  }),
  LanguageDescription.of({
    name: 'CSS',
    alias: ['css', 'scss'],
    extensions: ['css'],
    load: () => import('@codemirror/lang-css').then((m) => m.css()),
  }),
  LanguageDescription.of({
    name: 'YAML',
    alias: ['yaml', 'yml'],
    extensions: ['yaml', 'yml'],
    load: () => import('@codemirror/lang-yaml').then((m) => m.yaml()),
  }),
];

function isMarkdownExt(ext: string): boolean {
  return !ext || ext === 'md' || ext === 'markdown' || ext === 'mdown' || ext === 'mkd' || ext === 'mdx';
}

export function matchCodeLanguageForFile(filePath: string): LanguageDescription | null {
  const lower = filePath.toLowerCase();
  const ext = lower.includes('.') ? lower.slice(lower.lastIndexOf('.') + 1) : '';
  if (isMarkdownExt(ext)) return null;
  return (
    codeLanguageDescriptions.find(
      (desc) => desc.extensions.includes(ext) || desc.alias.includes(ext)
    ) ?? null
  );
}

export function languageExtensionForFile(filePath: string): Extension {
  const matched = matchCodeLanguageForFile(filePath);
  if (matched) {
    // Use already-loaded grammar synchronously if cached; otherwise EditorPane loads it asynchronously.
    return matched.support ?? [];
  }
  return markdown({
    base: markdownLanguage,
    codeLanguages: codeLanguageDescriptions,
  });
}

export async function loadLanguageForFile(filePath: string): Promise<Extension | null> {
  const matched = matchCodeLanguageForFile(filePath);
  if (!matched) return null;
  if (matched.support) return matched.support;
  return matched.load();
}

export function languageLabelForFile(filePath: string): string {
  const lower = filePath.toLowerCase();
  const ext = lower.includes('.') ? lower.slice(lower.lastIndexOf('.') + 1) : '';
  if (!ext || ext === 'md' || ext === 'markdown' || ext === 'mdx') return 'Markdown';
  const matched = codeLanguageDescriptions.find(
    (desc) => desc.extensions.includes(ext) || desc.alias.includes(ext)
  );
  return matched ? matched.name : ext.toUpperCase();
}

export const tnotesHighlightStyle = HighlightStyle.define([
  { tag: tags.heading1, color: 'var(--syn-heading1)', fontWeight: '700', fontSize: '1.26em' },
  { tag: tags.heading2, color: 'var(--syn-heading2)', fontWeight: '700', fontSize: '1.15em' },
  { tag: tags.heading3, color: 'var(--syn-heading3)', fontWeight: '600', fontSize: '1.07em' },
  { tag: [tags.heading4, tags.heading5, tags.heading6], color: 'var(--syn-heading3)', fontWeight: '600' },
  { tag: tags.strong, fontWeight: '700', color: 'var(--text-heading)' },
  { tag: tags.emphasis, fontStyle: 'italic', color: 'var(--text-primary)' },
  { tag: tags.strikethrough, textDecoration: 'line-through', color: 'var(--text-muted)' },
  { tag: tags.link, color: 'var(--syn-link)', textDecoration: 'underline' },
  { tag: tags.url, color: 'var(--syn-link)' },
  { tag: tags.quote, color: 'var(--text-secondary)', fontStyle: 'italic' },
  { tag: tags.monospace, color: 'var(--syn-code)', fontFamily: 'var(--font-mono)' },
  { tag: tags.keyword, color: 'var(--syn-keyword)' },
  { tag: [tags.operator, tags.punctuation], color: 'var(--syn-operator)' },
  { tag: [tags.string, tags.special(tags.string)], color: 'var(--syn-string)' },
  { tag: [tags.number, tags.bool, tags.null], color: 'var(--syn-number)' },
  { tag: [tags.function(tags.variableName), tags.function(tags.propertyName)], color: 'var(--syn-func)' },
  { tag: [tags.typeName, tags.className, tags.namespace], color: 'var(--syn-type)' },
  { tag: [tags.variableName, tags.propertyName], color: 'var(--syn-var)' },
  { tag: [tags.comment, tags.meta], color: 'var(--syn-comment)', fontStyle: 'italic' },
  { tag: tags.tagName, color: 'var(--syn-tag)' },
  { tag: tags.attributeName, color: 'var(--syn-attr)' },
  { tag: tags.processingInstruction, color: 'var(--syn-comment)' },
]);

export function buildEditorTheme(isDark: boolean): Extension {
  return EditorView.theme(
    {
      '&': {
        height: '100%',
        backgroundColor: 'var(--bg-editor)',
        color: 'var(--text-primary)',
        fontSize: 'var(--editor-font-size, 14px)',
        fontFamily: 'var(--font-editor, var(--font-mono))',
        fontFeatureSettings: 'var(--editor-font-ligatures, "calt" 1, "liga" 1)',
      },
      '.cm-scroller': {
        overflow: 'auto',
        fontFamily: 'var(--font-editor, var(--font-mono))',
        lineHeight: 'var(--editor-line-height, 1.7)',
        padding: '18px 0 80px 0',
      },
      '.cm-content': {
        caretColor: 'var(--accent)',
        padding: '0 28px 0 12px',
      },
      '.cm-cursor, .cm-dropCursor': {
        borderLeftColor: 'var(--accent)',
        borderLeftWidth: '2px',
      },
      '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
        backgroundColor: 'var(--cm-selection)',
      },
      '.cm-activeLine': {
        backgroundColor: 'var(--cm-active-line)',
      },
      '.cm-gutters': {
        backgroundColor: 'var(--bg-editor)',
        color: 'var(--cm-gutter)',
        border: 'none',
        paddingLeft: '12px',
        paddingRight: '8px',
        userSelect: 'none',
      },
      '.cm-activeLineGutter': {
        backgroundColor: 'transparent',
        color: 'var(--cm-gutter-active)',
        fontWeight: '600',
      },
      '.cm-foldGutter .cm-gutterElement': {
        color: 'var(--cm-gutter)',
        cursor: 'pointer',
      },
      '.cm-matchingBracket': {
        backgroundColor: 'var(--cm-match-bracket)',
        outline: '1px solid var(--accent-border)',
        borderRadius: '2px',
      },
      '.cm-selectionMatch': {
        backgroundColor: 'var(--cm-search-match)',
        borderRadius: '2px',
      },
      '.cm-panels': {
        backgroundColor: 'var(--bg-panel)',
        color: 'var(--text-primary)',
        borderBottom: '1px solid var(--border-subtle)',
      },
      '.cm-searchMatch': {
        backgroundColor: 'var(--cm-search-match)',
        outline: '1px solid var(--dirty)',
        borderRadius: '2px',
      },
      '.cm-searchMatch.cm-searchMatch-selected': {
        backgroundColor: 'var(--cm-search-selected)',
      },
      '.cm-tooltip': {
        backgroundColor: 'var(--bg-elevated)',
        border: '1px solid var(--border-strong)',
        borderRadius: '8px',
        boxShadow: 'var(--shadow-modal)',
        color: 'var(--text-primary)',
        overflow: 'hidden',
      },
      '.cm-tooltip-autocomplete > ul > li[aria-selected]': {
        backgroundColor: 'var(--accent-soft)',
        color: 'var(--text-heading)',
      },
    },
    { dark: isDark }
  );
}

export const tnotesEditorTheme = buildEditorTheme(true);

export function reconfigureThemeEffect(isDark: boolean): StateEffect<unknown> {
  return themeCompartment.reconfigure(buildEditorTheme(isDark));
}

export interface EditorCallbacks {
  onChange: (doc: string) => void;
  onCursorChange: (metrics: CursorMetrics) => void;
  onSave: () => void;
  getSnippets: () => Snippet[];
  formatting?: FormattingRules;
  isDarkTheme?: boolean;
}

/**
 * Counts whitespace-delimited words directly over CodeMirror's B-tree Text chunks
 * with zero full-document string or array allocations (OPT-01).
 */
export function countWordsInDoc(doc: EditorState['doc']): number {
  let words = 0;
  let inWord = false;
  const iter = doc.iter();
  while (!iter.next().done) {
    const chunk = iter.value;
    for (let i = 0; i < chunk.length; i++) {
      const code = chunk.charCodeAt(i);
      const isSpace =
        code === 32 || code === 9 || code === 10 || code === 13 || code === 12 || code === 11 || code === 160;
      if (isSpace) {
        inWord = false;
      } else if (!inWord) {
        inWord = true;
        words++;
      }
    }
  }
  return words;
}

/**
 * O(1) cursor & document size metrics (avoids full doc serialization on every cursor move, OPT-01).
 */
export function computeFastCursorMetrics(state: EditorState, wordCount: number): CursorMetrics {
  const head = state.selection.main.head;
  const line = state.doc.lineAt(head);
  return {
    line: line.number,
    col: head - line.from + 1,
    lineCount: state.doc.lines,
    wordCount,
    charCount: state.doc.length,
  };
}

export function computeCursorMetrics(state: EditorState): CursorMetrics {
  return computeFastCursorMetrics(state, countWordsInDoc(state.doc));
}

function resolveFormattingValues(formatting?: FormattingRules): {
  tabSize: number;
  indentStr: string;
  lineWrapping: boolean;
} {
  const tabSize = Math.max(1, Math.min(8, formatting?.tabSize ?? 2));
  const insertSpaces = formatting?.insertSpaces ?? true;
  const lineWrapping = formatting?.lineWrapping ?? true;
  return {
    tabSize,
    indentStr: insertSpaces ? ' '.repeat(tabSize) : '\t',
    lineWrapping,
  };
}

export function reconfigureFormattingEffects(formatting?: FormattingRules): StateEffect<unknown>[] {
  const { tabSize, indentStr, lineWrapping } = resolveFormattingValues(formatting);
  return [
    tabSizeCompartment.reconfigure(EditorState.tabSize.of(tabSize)),
    indentUnitCompartment.reconfigure(indentUnit.of(indentStr)),
    lineWrapCompartment.reconfigure(lineWrapping ? EditorView.lineWrapping : []),
  ];
}

export function createEditorState(
  doc: string,
  filePath: string,
  callbacks: EditorCallbacks
): EditorState {
  const snippetSource = createSnippetCompletionSource(callbacks.getSnippets, () => filePath);
  const { tabSize, indentStr, lineWrapping } = resolveFormattingValues(callbacks.formatting);

  let cachedWordCount = 0;
  let wordCountInitialized = false;
  let wordCountTimer: ReturnType<typeof setTimeout> | null = null;

  const extensions: Extension[] = [
    lineNumbers(),
    highlightActiveLineGutter(),
    highlightActiveLine(),
    history(),
    foldGutter(),
    drawSelection(),
    dropCursor(),
    EditorState.allowMultipleSelections.of(true),
    tabSizeCompartment.of(EditorState.tabSize.of(tabSize)),
    indentUnitCompartment.of(indentUnit.of(indentStr)),
    lineWrapCompartment.of(lineWrapping ? EditorView.lineWrapping : []),
    indentOnInput(),
    bracketMatching(),
    closeBrackets(),
    EditorState.languageData.of(() => [{ autocomplete: snippetSource }]),
    autocompletion({ activateOnTyping: true }),
    rectangularSelection(),
    crosshairCursor(),
    highlightSelectionMatches(),
    reviewCommentsExtension(),
    languageCompartment.of(languageExtensionForFile(filePath)),
    syntaxHighlighting(tnotesHighlightStyle),
    themeCompartment.of(buildEditorTheme(callbacks.isDarkTheme ?? true)),
    keymap.of([
      {
        key: 'Mod-s',
        preventDefault: true,
        run: () => {
          callbacks.onSave();
          return true;
        },
      },
      { key: 'Tab', run: nextSnippetField },
      { key: 'Shift-Tab', run: prevSnippetField },
      ...closeBracketsKeymap,
      ...defaultKeymap,
      ...searchKeymap,
      ...historyKeymap,
      ...foldKeymap,
      ...completionKeymap,
      indentWithTab,
    ]),
    EditorView.updateListener.of((update) => {
      if (!wordCountInitialized) {
        cachedWordCount = countWordsInDoc(update.state.doc);
        wordCountInitialized = true;
      }
      if (update.docChanged) {
        callbacks.onChange(update.state.doc.toString());
        callbacks.onCursorChange(computeFastCursorMetrics(update.state, cachedWordCount));
        if (wordCountTimer) clearTimeout(wordCountTimer);
        const latestState = update.state;
        wordCountTimer = setTimeout(() => {
          wordCountTimer = null;
          cachedWordCount = countWordsInDoc(latestState.doc);
          callbacks.onCursorChange(computeFastCursorMetrics(latestState, cachedWordCount));
        }, 150);
      } else if (update.selectionSet) {
        // Pure cursor movement: O(1), zero doc serialization (OPT-01).
        callbacks.onCursorChange(computeFastCursorMetrics(update.state, cachedWordCount));
      }
    }),
  ];

  return EditorState.create({ doc, extensions });
}

/**
 * Returns the fractional 1-based line number currently at the top of the CodeMirror viewport.
 */
export function getTopVisibleLine(view: EditorView): number {
  const scrollTop = view.scrollDOM.scrollTop;
  const block = view.lineBlockAtHeight(scrollTop);
  const line = view.state.doc.lineAt(block.from);
  const offsetWithinBlock = block.height > 0 ? (scrollTop - block.top) / block.height : 0;
  return Math.max(1, line.number + Math.max(0, Math.min(1, offsetWithinBlock)));
}

/**
 * Scrolls the CodeMirror viewport so the given fractional 1-based line appears near the top.
 */
export function scrollToFractionalLine(view: EditorView, fractionalLine: number): void {
  const maxLines = view.state.doc.lines;
  const clamped = Math.max(1, Math.min(maxLines, fractionalLine));
  const wholeLine = Math.floor(clamped);
  const frac = clamped - wholeLine;
  const lineInfo = view.state.doc.line(wholeLine);
  const block = view.lineBlockAt(lineInfo.from);
  view.scrollDOM.scrollTop = Math.max(0, block.top + frac * block.height);
}
