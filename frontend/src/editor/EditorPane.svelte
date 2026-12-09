<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { EditorState } from '@codemirror/state';
  import { EditorView } from '@codemirror/view';
  import {
    computeCursorMetrics,
    createEditorState,
    getTopVisibleLine,
    scrollToFractionalLine,
  } from './cmSetup';
  import type { CursorMetrics, Snippet } from '../lib/types';
  import { expandSnippetInView } from './snippets';

  interface Props {
    filePath: string;
    content: string;
    revision: number;
    snippets: Snippet[];
    onChange: (value: string) => void;
    onCursorChange: (metrics: CursorMetrics) => void;
    onSave: () => void;
    onUserScroll: (topLine: number, totalLines: number) => void;
  }

  let {
    filePath,
    content,
    revision,
    snippets,
    onChange,
    onCursorChange,
    onSave,
    onUserScroll,
  }: Props = $props();

  let hostEl: HTMLDivElement | undefined = $state();
  let view: EditorView | null = null;
  let currentPath = '';
  let lastRevision = -1;
  let suppressScrollUntil = 0;

  // Cache EditorState per tab path to retain undo/redo history and cursor selections across tab switches.
  const stateCache = new Map<string, EditorState>();

  function handleScroll() {
    if (!view) return;
    if (performance.now() < suppressScrollUntil) return;
    const topLine = getTopVisibleLine(view);
    onUserScroll(topLine, view.state.doc.lines);
  }

  function makeState(doc: string, path: string): EditorState {
    return createEditorState(doc, path, {
      onChange: (val) => onChange(val),
      onCursorChange: (metrics) => onCursorChange(metrics),
      onSave: () => onSave(),
      getSnippets: () => snippets,
    });
  }

  onMount(() => {
    if (!hostEl) return;
    const initialState = makeState(content, filePath);
    stateCache.set(filePath, initialState);
    currentPath = filePath;
    lastRevision = revision;

    view = new EditorView({
      state: initialState,
      parent: hostEl,
    });
    view.scrollDOM.addEventListener('scroll', handleScroll, { passive: true });
    onCursorChange(computeCursorMetrics(initialState));
  });

  $effect(() => {
    const targetPath = filePath;
    const targetContent = content;
    const targetRevision = revision;

    if (!view) return;

    // Tab switched -> preserve previous tab's EditorState and restore/create target state.
    if (targetPath !== currentPath) {
      if (currentPath) {
        stateCache.set(currentPath, view.state);
      }

      let nextState = stateCache.get(targetPath);
      if (!nextState || nextState.doc.toString() !== targetContent) {
        nextState = makeState(targetContent, targetPath);
        stateCache.set(targetPath, nextState);
      }

      view.setState(nextState);
      currentPath = targetPath;
      lastRevision = targetRevision;
      onCursorChange(computeCursorMetrics(nextState));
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

  export function scrollToLine(line: number): void {
    if (!view) return;
    suppressScrollUntil = performance.now() + 120;
    scrollToFractionalLine(view, line);
  }

  export function dropCachedTab(path: string): void {
    stateCache.delete(path);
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
