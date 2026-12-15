<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { EditorState } from '@codemirror/state';
  import { EditorView } from '@codemirror/view';
  import {
    computeCursorMetrics,
    createEditorState,
    getTopVisibleLine,
    languageCompartment,
    loadLanguageForFile,
    reconfigureFormattingEffects,
    reconfigureThemeEffect,
    scrollToFractionalLine,
  } from './cmSetup';
  import type { CursorMetrics, FormattingRules, ReviewComment, Snippet } from '../lib/types';
  import { expandSnippetInView } from './snippets';
  import { updateReviewComments } from './reviewComments';

  interface Props {
    workspaceRoot: string;
    filePath: string;
    content: string;
    revision: number;
    snippets: Snippet[];
    reviewComments: ReviewComment[];
    formatting?: FormattingRules;
    isDarkTheme?: boolean;
    onChange: (value: string) => void;
    onCursorChange: (metrics: CursorMetrics) => void;
    onSave: () => void;
    onUserScroll: (topLine: number, totalLines: number) => void;
  }

  let {
    workspaceRoot,
    filePath,
    content,
    revision,
    snippets,
    reviewComments,
    formatting,
    isDarkTheme = true,
    onChange,
    onCursorChange,
    onSave,
    onUserScroll,
  }: Props = $props();

  const MAX_CACHED_TABS = 25;

  let hostEl: HTMLDivElement | undefined = $state();
  let view: EditorView | null = null;
  let currentKey = '';
  let currentPath = '';
  let lastRevision = -1;
  let lastAppliedDark: boolean | null = null;
  let lastAppliedFmtKey = '';
  let suppressScrollUntil = 0;
  let scrollRafId: number | null = null;

  // Bounded LRU EditorState cache keyed by `${workspaceRoot}::${path}` (OPT-03).
  const stateCache = new Map<string, EditorState>();

  function cacheKey(wsRoot: string, path: string): string {
    return `${wsRoot}::${path}`;
  }

  function putCache(key: string, state: EditorState): void {
    if (stateCache.has(key)) {
      stateCache.delete(key);
    }
    stateCache.set(key, state);
    while (stateCache.size > MAX_CACHED_TABS) {
      const oldestKey = stateCache.keys().next().value;
      if (oldestKey === undefined || oldestKey === currentKey) break;
      stateCache.delete(oldestKey);
    }
  }

  function ensureLazyLanguageLoaded(path: string, key: string): void {
    void loadLanguageForFile(path).then((langExt) => {
      if (!langExt) return;
      if (view && currentKey === key) {
        view.dispatch({ effects: languageCompartment.reconfigure(langExt) });
      } else {
        const cached = stateCache.get(key);
        if (cached) {
          stateCache.set(key, cached.update({ effects: languageCompartment.reconfigure(langExt) }).state);
        }
      }
    });
  }

  function handleScroll() {
    if (!view) return;
    if (performance.now() < suppressScrollUntil) return;
    if (scrollRafId !== null) return;
    scrollRafId = requestAnimationFrame(() => {
      scrollRafId = null;
      if (!view || performance.now() < suppressScrollUntil) return;
      const topLine = getTopVisibleLine(view);
      onUserScroll(topLine, view.state.doc.lines);
    });
  }

  function makeState(doc: string, path: string): EditorState {
    return createEditorState(doc, path, {
      onChange: (val) => onChange(val),
      onCursorChange: (metrics) => onCursorChange(metrics),
      onSave: () => onSave(),
      getSnippets: () => snippets,
      formatting,
      isDarkTheme,
    });
  }

  onMount(() => {
    if (!hostEl) return;
    const key = cacheKey(workspaceRoot, filePath);
    const initialState = makeState(content, filePath);
    currentKey = key;
    currentPath = filePath;
    lastRevision = revision;
    lastAppliedDark = isDarkTheme;
    lastAppliedFmtKey = `${formatting?.tabSize ?? 2}:${formatting?.insertSpaces ?? true}:${formatting?.lineWrapping ?? true}`;
    putCache(key, initialState);

    view = new EditorView({
      state: initialState,
      parent: hostEl,
    });
    view.scrollDOM.addEventListener('scroll', handleScroll, { passive: true });
    updateReviewComments(view, reviewComments);
    onCursorChange(computeCursorMetrics(initialState));
    ensureLazyLanguageLoaded(filePath, key);
  });

  $effect(() => {
    const ws = workspaceRoot;
    const targetPath = filePath;
    const targetRevision = revision;
    const targetKey = cacheKey(ws, targetPath);
    // Untrack `content` so typing inside CodeMirror never re-triggers tab/revision reconciliation.
    const targetContent = untrack(() => content);

    if (!view) return;

    // Tab or workspace switched -> preserve previous tab's EditorState and restore/create target state.
    if (targetKey !== currentKey) {
      if (currentKey) {
        putCache(currentKey, view.state);
      }

      let nextState = stateCache.get(targetKey);
      if (!nextState || nextState.doc.toString() !== targetContent) {
        nextState = makeState(targetContent, targetPath);
      } else {
        // Ensure restored state picks up latest team formatting rules and color theme.
        nextState = nextState.update({
          effects: [...reconfigureFormattingEffects(formatting), reconfigureThemeEffect(isDarkTheme)],
        }).state;
      }

      currentKey = targetKey;
      currentPath = targetPath;
      lastRevision = targetRevision;
      putCache(targetKey, nextState);
      view.setState(nextState);
      onCursorChange(computeCursorMetrics(nextState));
      ensureLazyLanguageLoaded(targetPath, targetKey);
      view.focus();
      return;
    }

    // Same tab externally reloaded from disk (revision bumped).
    if (targetRevision !== lastRevision) {
      lastRevision = targetRevision;
      if (view.state.doc.toString() !== targetContent) {
        view.dispatch({
          changes: { from: 0, to: view.state.doc.length, insert: targetContent },
        });
      }
    }
  });

  // Live-apply `.doceditor/config.yaml` formatting rules via Compartments without resetting undo history (BUG-08).
  $effect(() => {
    const fmtKey = `${formatting?.tabSize ?? 2}:${formatting?.insertSpaces ?? true}:${formatting?.lineWrapping ?? true}`;
    if (fmtKey === lastAppliedFmtKey) return;
    lastAppliedFmtKey = fmtKey;
    if (!view) return;

    const effects = reconfigureFormattingEffects(formatting);
    view.dispatch({ effects });
    for (const [k, st] of stateCache.entries()) {
      if (k !== currentKey) {
        stateCache.set(k, st.update({ effects }).state);
      }
    }
  });

  // Live-switch CodeMirror dark/light base theme without recreating state or losing undo history.
  $effect(() => {
    const dark = isDarkTheme;
    if (dark === lastAppliedDark) return;
    lastAppliedDark = dark;
    if (!view) return;

    const fx = reconfigureThemeEffect(dark);
    view.dispatch({ effects: fx });
    for (const [k, st] of stateCache.entries()) {
      if (k !== currentKey) {
        stateCache.set(k, st.update({ effects: fx }).state);
      }
    }
  });

  // Sync PR/MR inline review comments into CodeMirror decorations whenever comments or active file change.
  $effect(() => {
    const comments = reviewComments;
    const _path = filePath;
    void _path;
    if (!view) return;
    updateReviewComments(view, comments);
  });

  export function scrollToLine(line: number): void {
    if (!view) return;
    suppressScrollUntil = performance.now() + 120;
    scrollToFractionalLine(view, line);
  }

  export function jumpToLine(lineNumber: number): void {
    if (!view) return;
    const clamped = Math.max(1, Math.min(view.state.doc.lines, Math.floor(lineNumber)));
    const line = view.state.doc.line(clamped);
    view.dispatch({
      selection: { anchor: line.from },
      effects: EditorView.scrollIntoView(line.from, { y: 'center' }),
    });
    view.focus();
  }

  export function dropCachedTab(path: string): void {
    stateCache.delete(cacheKey(workspaceRoot, path));
    // Also purge any matching path prefix if a directory was deleted.
    const prefix = cacheKey(workspaceRoot, `${path}/`);
    for (const k of Array.from(stateCache.keys())) {
      if (k.startsWith(prefix)) stateCache.delete(k);
    }
  }

  export function renameCachedTab(oldPath: string, newPath: string): void {
    const oldKey = cacheKey(workspaceRoot, oldPath);
    const newKey = cacheKey(workspaceRoot, newPath);
    const existing = stateCache.get(oldKey);
    if (existing) {
      stateCache.delete(oldKey);
      stateCache.set(newKey, existing);
    }
    if (currentKey === oldKey) {
      currentKey = newKey;
      currentPath = newPath;
    }
    const oldPrefix = cacheKey(workspaceRoot, `${oldPath}/`);
    const newPrefix = cacheKey(workspaceRoot, `${newPath}/`);
    for (const [k, st] of Array.from(stateCache.entries())) {
      if (k.startsWith(oldPrefix)) {
        const mapped = newPrefix + k.slice(oldPrefix.length);
        stateCache.delete(k);
        stateCache.set(mapped, st);
        if (currentKey === k) {
          currentKey = mapped;
          currentPath = newPath + currentPath.slice(oldPath.length);
        }
      }
    }
  }

  export function clearWorkspaceCache(): void {
    stateCache.clear();
    currentKey = '';
    currentPath = '';
  }

  export function focusEditor(): void {
    view?.focus();
  }

  export function insertSnippet(snippet: Snippet): void {
    if (!view) return;
    expandSnippetInView(view, snippet);
  }

  export function insertText(text: string): void {
    if (!view) return;
    const { from, to } = view.state.selection.main;
    view.dispatch({
      changes: { from, to, insert: text },
      selection: { anchor: from + text.length },
    });
    view.focus();
  }

  onDestroy(() => {
    if (scrollRafId !== null) {
      cancelAnimationFrame(scrollRafId);
      scrollRafId = null;
    }
    if (view) {
      view.scrollDOM.removeEventListener('scroll', handleScroll);
      view.destroy();
      view = null;
    }
    stateCache.clear();
  });
</script>

<div class="editor-host" bind:this={hostEl}></div>

<style>
  .editor-host {
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--bg-editor);
  }
</style>
