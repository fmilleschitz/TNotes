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
  let lastRenderedPath = '';
  let lastRenderedHtml = '';
  let suppressScrollUntil = 0;
  let scrollRafId: number | null = null;
  let anchorRafId: number | null = null;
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

  function rewriteWorkspaceImages(container: ParentNode, docPath: string): void {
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
    }
  }

  function scheduleRefreshAnchors(): void {
    if (anchorRafId !== null) return;
    anchorRafId = requestAnimationFrame(() => {
      anchorRafId = null;
      if (!scrollEl) {
        cachedAnchors = [];
        return;
      }
      cachedAnchors = collectLineAnchors(scrollEl);
    });
  }

  /**
   * Incrementally patches top-level preview blocks against a pre-rendered fragment so unchanged
   * paragraphs, images, code blocks, and KaTeX formulas stay mounted with zero flicker/reflow.
   */
  function patchPreviewDOM(target: HTMLElement, incoming: DocumentFragment): void {
    const nextNodes = Array.from(incoming.childNodes);
    const oldNodes = Array.from(target.childNodes);
    const shared = Math.min(oldNodes.length, nextNodes.length);

    for (let i = 0; i < shared; i++) {
      const oldNode = oldNodes[i];
      const newNode = nextNodes[i];
      if (!oldNode.isEqualNode(newNode)) {
        oldNode.replaceWith(newNode);
        attachImageLoadListeners(newNode);
      }
    }
    if (nextNodes.length > shared) {
      const tail = document.createDocumentFragment();
      for (let i = shared; i < nextNodes.length; i++) {
        attachImageLoadListeners(nextNodes[i]);
        tail.appendChild(nextNodes[i]);
      }
      target.appendChild(tail);
    } else if (oldNodes.length > shared) {
      for (let i = oldNodes.length - 1; i >= shared; i--) {
        oldNodes[i].remove();
      }
    }
  }

  function attachImageLoadListeners(node: ChildNode): void {
    if (!(node instanceof HTMLElement)) return;
    if (node.tagName === 'IMG') {
      node.addEventListener('load', scheduleRefreshAnchors, { once: true });
      return;
    }
    for (const img of node.querySelectorAll('img')) {
      img.addEventListener('load', scheduleRefreshAnchors, { once: true });
    }
  }

  async function executeRender(path: string, text: string, seq: number) {
    try {
      const html = await renderDocument(path, text);
      if (seq !== renderSeq || !articleEl) return;
      renderError = null;

      if (path === lastRenderedPath && html === lastRenderedHtml) return;
      lastRenderedPath = path;
      lastRenderedHtml = html;

      const tpl = document.createElement('template');
      tpl.innerHTML = html;
      rewriteWorkspaceImages(tpl.content, path);
      await renderMathInContainer(tpl.content);
      if (seq !== renderSeq || !articleEl) return;

      patchPreviewDOM(articleEl, tpl.content);
      scheduleRefreshAnchors();
    } catch (err) {
      if (seq !== renderSeq) return;
      renderError = err instanceof Error ? err.message : String(err);
    }
  }

  onMount(() => {
    if (articleEl && typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(() => {
        scheduleRefreshAnchors();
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
    if (anchorRafId !== null) cancelAnimationFrame(anchorRafId);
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
