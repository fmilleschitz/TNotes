<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { renderMathInContainer } from './katexRender';
  import {
    collectLineAnchors,
    computeEditorLineFromPreview,
    computePreviewScrollTop,
    type LineAnchor,
  } from './scrollSync';

  interface Props {
    filePath: string;
    content: string;
    totalLines: number;
    renderDocument: (filePath: string, content: string) => Promise<string>;
    onUserScroll: (fractionalLine: number) => void;
    onOpenRelativeLink: (relPath: string) => void;
    onOpenExternalURL: (url: string) => void;
  }

  let {
    filePath,
    content,
    totalLines,
    renderDocument,
    onUserScroll,
    onOpenRelativeLink,
    onOpenExternalURL,
  }: Props = $props();

  let scrollEl: HTMLDivElement | undefined = $state();
  let articleEl: HTMLElement | undefined = $state();
  let renderError = $state<string | null>(null);

  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let renderSeq = 0;
  let suppressScrollUntil = 0;
  let scrollRafId: number | null = null;
  let cachedAnchors: LineAnchor[] = [];
  let resizeObserver: ResizeObserver | null = null;

  /**
   * Resolves a relative link/image path against the active document's workspace directory.
   * Returns null if the resolved path attempts to escape the workspace root.
   */
  function resolveWorkspaceRelative(docPath: string, rawRef: string): string | null {
    const cleanRef = rawRef.split(/[?#]/)[0]?.trim() ?? '';
    if (!cleanRef) return null;
    let decoded = cleanRef;
    try {
      decoded = decodeURIComponent(cleanRef);
    } catch {
      // Keep raw string if malformed percent-encoding.
    }
    const baseParts = docPath.includes('/') ? docPath.split('/').slice(0, -1) : [];
    const refParts = decoded.replace(/\\/g, '/').split('/');
    const stack = decoded.startsWith('/') ? [] : [...baseParts];
    for (const part of refParts) {
      if (!part || part === '.') continue;
      if (part === '..') {
        if (stack.length === 0) return null;
        stack.pop();
      } else {
        stack.push(part);
      }
    }
    return stack.length > 0 ? stack.join('/') : null;
  }

  function rewriteWorkspaceImages(container: HTMLElement, docPath: string): void {
    const imgs = container.querySelectorAll<HTMLImageElement>('img[src]');
    for (const img of imgs) {
      const rawSrc = (img.getAttribute('src') ?? '').trim();
      const lower = rawSrc.toLowerCase();
      if (
        !rawSrc ||
        lower.startsWith('http://') ||
        lower.startsWith('https://') ||
        lower.startsWith('data:') ||
        lower.startsWith('blob:') ||
        rawSrc.startsWith('//') ||
        rawSrc.startsWith('/workspace-asset/')
      ) {
        continue;
      }
      const resolved = resolveWorkspaceRelative(docPath, rawSrc);
      if (!resolved) continue;
      const encoded = resolved.split('/').map(encodeURIComponent).join('/');
      img.setAttribute('src', `/workspace-asset/${encoded}`);
      img.addEventListener('load', refreshAnchors, { once: true });
    }
  }

  function refreshAnchors(): void {
    if (!scrollEl) {
      cachedAnchors = [];
      return;
    }
    cachedAnchors = collectLineAnchors(scrollEl);
  }

  async function executeRender(path: string, text: string, seq: number) {
    try {
      const html = await renderDocument(path, text);
      if (seq !== renderSeq || !articleEl) return;
      renderError = null;
      articleEl.innerHTML = html;
      rewriteWorkspaceImages(articleEl, path);
      renderMathInContainer(articleEl);
      refreshAnchors();
    } catch (err) {
      if (seq !== renderSeq) return;
      renderError = err instanceof Error ? err.message : String(err);
    }
  }

  onMount(() => {
    if (articleEl && typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(() => {
        refreshAnchors();
      });
      resizeObserver.observe(articleEl);
    }
  });

  // Live preview render via Go IPC with ~50 ms debounce.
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
    if (scrollRafId !== null) return;
    scrollRafId = requestAnimationFrame(() => {
      scrollRafId = null;
      if (!scrollEl || performance.now() < suppressScrollUntil) return;
      const targetLine = computeEditorLineFromPreview(scrollEl, totalLines, cachedAnchors);
      onUserScroll(targetLine);
    });
  }

  function handlePreviewClick(e: MouseEvent) {
    const anchor = (e.target as HTMLElement | null)?.closest('a');
    if (!anchor) return;
    const href = (anchor.getAttribute('href') ?? '').trim();
    if (!href) return;

    e.preventDefault();

    if (href.startsWith('#')) {
      const targetId = decodeURIComponent(href.slice(1));
      const targetEl = articleEl?.querySelector<HTMLElement>(`[id="${CSS.escape(targetId)}"]`);
      targetEl?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      return;
    }

    const lower = href.toLowerCase();
    if (lower.startsWith('http://') || lower.startsWith('https://') || lower.startsWith('mailto:')) {
      onOpenExternalURL(href);
      return;
    }

    // Relative link inside the workspace (e.g. `./spec.md`, `../README.md#intro`) (BUG-11.2).
    if (!lower.includes(':')) {
      const resolved = resolveWorkspaceRelative(filePath, href);
      if (resolved) {
        onOpenRelativeLink(resolved);
      }
    }
  }

  export function syncFromEditorLine(editorLine: number, linesCount: number): void {
    if (!scrollEl) return;
    suppressScrollUntil = performance.now() + 120;
    scrollEl.scrollTop = computePreviewScrollTop(scrollEl, editorLine, linesCount, cachedAnchors);
  }

  onDestroy(() => {
    if (debounceTimer) clearTimeout(debounceTimer);
    if (scrollRafId !== null) cancelAnimationFrame(scrollRafId);
    resizeObserver?.disconnect();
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
