import {
  EditorState,
  type Extension,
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
import { go } from '@codemirror/lang-go';
import { javascript } from '@codemirror/lang-javascript';
import { python } from '@codemirror/lang-python';
import { rust } from '@codemirror/lang-rust';
import { java } from '@codemirror/lang-java';
import { cpp } from '@codemirror/lang-cpp';
import { sql } from '@codemirror/lang-sql';
import { json } from '@codemirror/lang-json';
import { html } from '@codemirror/lang-html';
import { css } from '@codemirror/lang-css';
import { yaml } from '@codemirror/lang-yaml';
import type { CursorMetrics, FormattingRules, Snippet } from '../lib/types';
import { createSnippetCompletionSource } from './snippets';
import { reviewCommentsExtension } from './reviewComments';

/**
 * Lezer language registry for Markdown fenced code blocks and standalone code files.
 * Covers all languages listed in Spec.md (C, Go, JS/TS, Python, Java, Rust, SQL, Markdown)
 * plus common documentation formats (JSON, HTML, CSS, YAML).
 */
export const codeLanguageDescriptions: LanguageDescription[] = [
  LanguageDescription.of({
    name: 'Go',
    alias: ['go', 'golang'],
    extensions: ['go'],
    support: go(),
  }),
  LanguageDescription.of({
    name: 'JavaScript',
    alias: ['js', 'javascript', 'jsx', 'mjs', 'cjs'],
    extensions: ['js', 'jsx', 'mjs', 'cjs'],
    support: javascript({ jsx: true }),
  }),
  LanguageDescription.of({
    name: 'TypeScript',
    alias: ['ts', 'typescript', 'tsx', 'mts'],
    extensions: ['ts', 'tsx', 'mts'],
    support: javascript({ typescript: true, jsx: true }),
  }),
  LanguageDescription.of({
    name: 'Python',
    alias: ['py', 'python', 'python3'],
    extensions: ['py'],
    support: python(),
  }),
  LanguageDescription.of({
    name: 'Rust',
    alias: ['rs', 'rust'],
    extensions: ['rs'],
    support: rust(),
  }),
  LanguageDescription.of({
    name: 'Java',
    alias: ['java'],
    extensions: ['java'],
    support: java(),
  }),
  LanguageDescription.of({
    name: 'C/C++',
    alias: ['c', 'h', 'cpp', 'c++', 'cc', 'cxx', 'hpp'],
    extensions: ['c', 'h', 'cpp', 'cc', 'cxx', 'hpp'],
    support: cpp(),
  }),
  LanguageDescription.of({
    name: 'SQL',
    alias: ['sql', 'sqlite', 'postgres', 'postgresql', 'mysql'],
    extensions: ['sql'],
    support: sql(),
  }),
  LanguageDescription.of({
    name: 'JSON',
    alias: ['json', 'jsonc'],
    extensions: ['json'],
    support: json(),
  }),
  LanguageDescription.of({
    name: 'HTML',
    alias: ['html', 'htm', 'xml', 'svg', 'svelte'],
    extensions: ['html', 'htm', 'xml', 'svg', 'svelte'],
    support: html(),
  }),
  LanguageDescription.of({
    name: 'CSS',
    alias: ['css', 'scss'],
    extensions: ['css'],
    support: css(),
  }),
  LanguageDescription.of({
    name: 'YAML',
    alias: ['yaml', 'yml'],
    extensions: ['yaml', 'yml'],
    support: yaml(),
  }),
];

export function languageExtensionForFile(filePath: string): Extension {
  const lower = filePath.toLowerCase();
  const ext = lower.includes('.') ? lower.slice(lower.lastIndexOf('.') + 1) : '';

  if (!ext || ext === 'md' || ext === 'markdown' || ext === 'mdown' || ext === 'mkd' || ext === 'mdx') {
    return markdown({
      base: markdownLanguage,
      codeLanguages: codeLanguageDescriptions,
    });
  }

  const matched = codeLanguageDescriptions.find(
    (desc) => desc.extensions.includes(ext) || desc.alias.includes(ext)
  );
  if (matched?.support) {
    return matched.support;
  }

  return markdown({
    base: markdownLanguage,
    codeLanguages: codeLanguageDescriptions,
  });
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
  { tag: tags.heading1, color: '#93c5fd', fontWeight: '700', fontSize: '1.28em' },
  { tag: tags.heading2, color: '#a5b4fc', fontWeight: '700', fontSize: '1.16em' },
  { tag: tags.heading3, color: '#c4b5fd', fontWeight: '600', fontSize: '1.08em' },
  { tag: [tags.heading4, tags.heading5, tags.heading6], color: '#ddd6fe', fontWeight: '600' },
  { tag: tags.strong, fontWeight: '700', color: '#f8fafc' },
  { tag: tags.emphasis, fontStyle: 'italic', color: '#e2e8f0' },
  { tag: tags.strikethrough, textDecoration: 'line-through', color: '#64748b' },
  { tag: tags.link, color: '#38bdf8', textDecoration: 'underline' },
  { tag: tags.url, color: '#38bdf8' },
  { tag: tags.quote, color: '#94a3b8', fontStyle: 'italic' },
  { tag: tags.monospace, color: '#7dd3fc', fontFamily: 'var(--font-mono)' },
  { tag: tags.keyword, color: '#c084fc' },
  { tag: [tags.operator, tags.punctuation], color: '#94a3b8' },
  { tag: [tags.string, tags.special(tags.string)], color: '#86efac' },
  { tag: [tags.number, tags.bool, tags.null], color: '#fbbf24' },
  { tag: [tags.function(tags.variableName), tags.function(tags.propertyName)], color: '#60a5fa' },
  { tag: [tags.typeName, tags.className, tags.namespace], color: '#f472b6' },
  { tag: [tags.variableName, tags.propertyName], color: '#e2e8f0' },
  { tag: [tags.comment, tags.meta], color: '#64748b', fontStyle: 'italic' },
  { tag: tags.tagName, color: '#f87171' },
  { tag: tags.attributeName, color: '#fbbf24' },
  { tag: tags.processingInstruction, color: '#64748b' },
]);

export const tnotesEditorTheme = EditorView.theme(
  {
    '&': {
      height: '100%',
      backgroundColor: 'var(--bg-editor)',
      color: 'var(--text-primary)',
      fontSize: '14px',
      fontFamily: 'var(--font-mono)',
    },
    '.cm-scroller': {
      overflow: 'auto',
      fontFamily: 'var(--font-mono)',
      lineHeight: '1.65',
      padding: '12px 0 64px 0',
    },
    '.cm-content': {
      caretColor: '#38bdf8',
      padding: '0 24px 0 8px',
    },
    '.cm-cursor, .cm-dropCursor': {
      borderLeftColor: '#38bdf8',
      borderLeftWidth: '2px',
    },
    '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
      backgroundColor: 'rgba(56, 189, 248, 0.22)',
    },
    '.cm-activeLine': {
      backgroundColor: 'rgba(148, 163, 184, 0.06)',
    },
    '.cm-gutters': {
      backgroundColor: 'var(--bg-editor)',
      color: '#475569',
      border: 'none',
      paddingLeft: '8px',
      paddingRight: '8px',
      userSelect: 'none',
    },
    '.cm-activeLineGutter': {
      backgroundColor: 'transparent',
      color: '#94a3b8',
    },
    '.cm-foldGutter .cm-gutterElement': {
      color: '#475569',
      cursor: 'pointer',
    },
    '.cm-matchingBracket': {
      backgroundColor: 'rgba(56, 189, 248, 0.2)',
      outline: '1px solid rgba(56, 189, 248, 0.45)',
    },
    '.cm-selectionMatch': {
      backgroundColor: 'rgba(251, 191, 36, 0.16)',
    },
    '.cm-panels': {
      backgroundColor: 'var(--bg-panel)',
      color: 'var(--text-primary)',
      borderBottom: '1px solid var(--border-subtle)',
    },
    '.cm-searchMatch': {
      backgroundColor: 'rgba(251, 191, 36, 0.25)',
      outline: '1px solid rgba(251, 191, 36, 0.5)',
    },
    '.cm-searchMatch.cm-searchMatch-selected': {
      backgroundColor: 'rgba(56, 189, 248, 0.35)',
    },
    '.cm-tooltip': {
      backgroundColor: 'var(--bg-elevated)',
      border: '1px solid var(--border-strong)',
      borderRadius: '6px',
      color: 'var(--text-primary)',
    },
  },
  { dark: true }
);

export interface EditorCallbacks {
  onChange: (doc: string) => void;
  onCursorChange: (metrics: CursorMetrics) => void;
  onSave: () => void;
  getSnippets: () => Snippet[];
  formatting?: FormattingRules;
}

export function computeCursorMetrics(state: EditorState): CursorMetrics {
  const head = state.selection.main.head;
  const line = state.doc.lineAt(head);
  const text = state.doc.toString();
  const trimmed = text.trim();
  const wordCount = trimmed ? trimmed.split(/\s+/).length : 0;
  return {
    line: line.number,
    col: head - line.from + 1,
    lineCount: state.doc.lines,
    wordCount,
    charCount: text.length,
  };
}

export function createEditorState(
  doc: string,
  filePath: string,
  callbacks: EditorCallbacks
): EditorState {
  const languageCompartment = new Compartment();
  const snippetSource = createSnippetCompletionSource(callbacks.getSnippets, () => filePath);
  const tabSize = callbacks.formatting?.tabSize ?? 2;
  const lineWrapping = callbacks.formatting?.lineWrapping ?? true;

  const extensions: Extension[] = [
    lineNumbers(),
    highlightActiveLineGutter(),
    highlightActiveLine(),
    history(),
    foldGutter(),
    drawSelection(),
    dropCursor(),
    EditorState.allowMultipleSelections.of(true),
    EditorState.tabSize.of(tabSize),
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
    tnotesEditorTheme,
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
      if (update.docChanged) {
        callbacks.onChange(update.state.doc.toString());
      }
      if (update.docChanged || update.selectionSet) {
        callbacks.onCursorChange(computeCursorMetrics(update.state));
      }
    }),
  ];

  if (lineWrapping) {
    extensions.push(EditorView.lineWrapping);
  }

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
