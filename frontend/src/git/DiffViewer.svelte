<script lang="ts">
  import { onDestroy } from 'svelte';
  import { EditorState } from '@codemirror/state';
  import { EditorView, lineNumbers } from '@codemirror/view';
  import { syntaxHighlighting } from '@codemirror/language';
  import { MergeView } from '@codemirror/merge';
  import {
    buildEditorTheme,
    languageCompartment,
    languageExtensionForFile,
    loadLanguageForFile,
    tnotesHighlightStyle,
  } from '../editor/cmSetup';
  import type { GitFileDiff } from '../lib/types';

  interface Props {
    diff: GitFileDiff;
    isDarkTheme?: boolean;
    onSwitchMode: (staged: boolean) => void;
    onStageToggle: () => void;
    onOpenInEditor: () => void;
    onClose: () => void;
  }

  let { diff, isDarkTheme = true, onSwitchMode, onStageToggle, onOpenInEditor, onClose }: Props = $props();

  let hostEl: HTMLDivElement | undefined = $state();
  let mergeView: MergeView | null = null;

  const mergeTheme = EditorView.theme({
    '&.cm-merge-a .cm-changedLine': {
      backgroundColor: 'rgba(248, 113, 113, 0.13)',
    },
    '&.cm-merge-a .cm-changedText': {
      backgroundColor: 'rgba(248, 113, 113, 0.28)',
      borderRadius: '2px',
    },
    '&.cm-merge-b .cm-changedLine': {
      backgroundColor: 'rgba(52, 211, 153, 0.12)',
    },
    '&.cm-merge-b .cm-changedText': {
      backgroundColor: 'rgba(52, 211, 153, 0.28)',
      borderRadius: '2px',
    },
    '.cm-deletedChunk': {
      backgroundColor: 'rgba(248, 113, 113, 0.1)',
    },
  });

  $effect(() => {
    const current = diff;
    const container = hostEl;
    const dark = isDarkTheme;

    if (mergeView) {
      mergeView.destroy();
      mergeView = null;
    }
    if (!container || current.isBinary) return;

    const langExt = languageExtensionForFile(current.path);
    const sharedExtensions = [
      lineNumbers(),
      EditorView.editable.of(false),
      EditorState.readOnly.of(true),
      EditorView.lineWrapping,
      languageCompartment.of(langExt),
      syntaxHighlighting(tnotesHighlightStyle),
      buildEditorTheme(dark),
      mergeTheme,
    ];

    const created = new MergeView({
      parent: container,
      a: {
        doc: current.original,
        extensions: sharedExtensions,
      },
      b: {
        doc: current.modified,
        extensions: sharedExtensions,
      },
      highlightChanges: true,
      gutter: true,
      collapseUnchanged: { margin: 3, minSize: 5 },
    });
    mergeView = created;

    void loadLanguageForFile(current.path).then((loaded) => {
      if (!loaded || mergeView !== created) return;
      const fx = languageCompartment.reconfigure(loaded);
      created.a.dispatch({ effects: fx });
      created.b.dispatch({ effects: fx });
    });
  });

  onDestroy(() => {
    if (mergeView) {
      mergeView.destroy();
      mergeView = null;
    }
  });
</script>

<div class="diff-shell">
  <div class="diff-header">
    <div class="diff-title-group">
      <span class="diff-badge">DIFF</span>
      <span class="diff-path" title={diff.path}>{diff.path}</span>
      {#if diff.isNew}
        <span class="pill new">New File</span>
      {:else if diff.isDeleted}
        <span class="pill del">Deleted</span>
      {/if}
    </div>

    <div class="diff-actions">
      <div class="mode-toggle">
        <button
          type="button"
          class:active={!diff.staged}
          onclick={() => onSwitchMode(false)}
        >
          Working Tree
        </button>
        <button
          type="button"
          class:active={diff.staged}
          onclick={() => onSwitchMode(true)}
        >
          Staged
        </button>
      </div>

      <button type="button" class="btn" onclick={onStageToggle}>
        {diff.staged ? 'Unstage' : 'Stage'}
      </button>

      {#if !diff.isDeleted}
        <button type="button" class="btn" onclick={onOpenInEditor}>
          Open File
        </button>
      {/if}

      <button type="button" class="btn close" onclick={onClose}>
        Close (Esc)
      </button>
    </div>
  </div>

  <div class="diff-subbar">
    <div class="pane-label orig">← {diff.originalLabel}</div>
    <div class="pane-label mod">{diff.modifiedLabel} →</div>
  </div>

  {#if diff.isBinary}
    <div class="binary-notice">
      Binary file cannot be rendered in side-by-side text diff.
    </div>
  {:else}
    <div class="merge-host" bind:this={hostEl}></div>
  {/if}
</div>

<style>
  .diff-shell {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
    min-width: 0;
    background: var(--bg-editor);
  }

  .diff-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 8px 14px;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .diff-title-group {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .diff-badge {
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
    padding: 2px 6px;
    border-radius: 4px;
    background: var(--accent-soft);
    color: var(--accent);
  }

  .diff-path {
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .pill {
    font-size: 10.5px;
    padding: 1px 6px;
    border-radius: 999px;
    font-weight: 600;
  }

  .pill.new {
    background: rgba(52, 211, 153, 0.14);
    color: var(--success);
  }

  .pill.del {
    background: rgba(248, 113, 113, 0.16);
    color: var(--danger);
  }

  .diff-actions {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }

  .mode-toggle {
    display: inline-flex;
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    overflow: hidden;
  }

  .mode-toggle button {
    background: transparent;
    border: none;
    padding: 4px 9px;
    font-size: 11.5px;
    color: var(--text-muted);
    cursor: pointer;
  }

  .mode-toggle button.active {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    padding: 4px 9px;
    font-size: 11.5px;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .btn:hover {
    color: var(--text-primary);
    border-color: var(--accent);
  }

  .btn.close:hover {
    border-color: var(--danger);
    color: var(--danger);
  }

  .diff-subbar {
    display: grid;
    grid-template-columns: 1fr 1fr;
    border-bottom: 1px solid var(--border-subtle);
    background: var(--bg-sidebar);
    font-size: 11px;
    font-family: var(--font-mono);
    flex-shrink: 0;
  }

  .pane-label {
    padding: 4px 12px;
  }

  .pane-label.orig {
    color: var(--danger);
    border-right: 1px solid var(--border-subtle);
  }

  .pane-label.mod {
    color: var(--success);
  }

  .binary-notice {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-muted);
    font-size: 13px;
  }

  .merge-host {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }

  .merge-host :global(.cm-mergeView) {
    height: 100%;
  }

  .merge-host :global(.cm-mergeViewEditors) {
    height: 100%;
  }

  .merge-host :global(.cm-mergeViewEditor) {
    overflow: auto;
    border-right: 1px solid var(--border-subtle);
  }
</style>
