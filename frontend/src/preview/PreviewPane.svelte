<script lang="ts">
  import { onDestroy } from 'svelte';
  import { renderMathInContainer } from './katexRender';
  import { computeEditorLineFromPreview, computePreviewScrollTop } from './scrollSync';

  interface Props {
    filePath: string;
    content: string;
    totalLines: number;
    renderDocument: (filePath: string, content: string) => Promise<string>;
    onUserScroll: (fractionalLine: number) => void;
  }

  let { filePath, content, totalLines, renderDocument, onUserScroll }: Props = $props();

  let scrollEl: HTMLDivElement | undefined = $state();
  let articleEl: HTMLElement | undefined = $state();
  let renderError = $state<string | null>(null);

  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let renderSeq = 0;
  let suppressScrollUntil = 0;

  async function executeRender(path: string, text: string, seq: number) {
    try {
      const html = await renderDocument(path, text);
      if (seq !== renderSeq || !articleEl) return;
      renderError = null;
      articleEl.innerHTML = html;
      renderMathInContainer(articleEl);
    } catch (err) {
      if (seq !== renderSeq) return;
      renderError = err instanceof Error ? err.message : String(err);
    }
  }

  // Live preview render via Go IPC with ~50 ms debounce (Spec.md Milestone 1).
  $effect(() => {
    const path = filePath;
    const text = content;
    const seq = ++renderSeq;

    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      void executeRender(path, text, seq);
    }, 50);
  });

  function handleScroll() {
    if (!scrollEl) return;
    if (performance.now() < suppressScrollUntil) return;
    const targetLine = computeEditorLineFromPreview(scrollEl, totalLines);
    onUserScroll(targetLine);
  }

  function handlePreviewClick(e: MouseEvent) {
    const anchor = (e.target as HTMLElement | null)?.closest('a');
    if (!anchor) return;
    const href = anchor.getAttribute('href') ?? '';
    if (href.startsWith('#')) {
      e.preventDefault();
      const targetId = href.slice(1);
      const targetEl = articleEl?.querySelector<HTMLElement>(`[id="${CSS.escape(targetId)}"]`);
      targetEl?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      return;
    }
    // Prevent external links from replacing the Wails WebView document.
    e.preventDefault();
  }

  export function syncFromEditorLine(editorLine: number, linesCount: number): void {
    if (!scrollEl) return;
    suppressScrollUntil = performance.now() + 120;
    scrollEl.scrollTop = computePreviewScrollTop(scrollEl, editorLine, linesCount);
  }

  onDestroy(() => {
    if (debounceTimer) clearTimeout(debounceTimer);
  });
</script>

<div class="preview-pane" bind:this={scrollEl} onscroll={handleScroll}>
  {#if renderError}
    <div class="preview-error">Preview render failed: {renderError}</div>
  {/if}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <article
    class="md-preview"
    bind:this={articleEl}
    onclick={handlePreviewClick}
  ></article>
</div>

<style>
  .preview-pane {
    width: 100%;
    height: 100%;
    overflow-y: auto;
    background: var(--bg-preview);
  }

  .preview-error {
    margin: 12px 24px;
    padding: 10px 14px;
    border-radius: 6px;
    background: rgba(248, 113, 113, 0.12);
    border: 1px solid rgba(248, 113, 113, 0.4);
    color: var(--danger);
    font-size: 12.5px;
  }
</style>
