/**
 * Bidirectional scroll synchronization between CodeMirror 6 source lines
 * and Goldmark preview elements annotated with `data-line="<1-based line>"`.
 * Uses cached anchor geometry and O(log N) binary search to stay 60fps on large docs (OPT-02).
 */

export interface LineAnchor {
  line: number;
  top: number;
}

export function collectLineAnchors(container: HTMLElement): LineAnchor[] {
  const nodes = container.querySelectorAll<HTMLElement>('[data-line]');
  if (nodes.length === 0) return [];

  const containerRect = container.getBoundingClientRect();
  const scrollTop = container.scrollTop;
  const seen = new Map<number, number>();

  for (const node of nodes) {
    const line = Number.parseInt(node.dataset.line ?? '', 10);
    if (!Number.isFinite(line) || line < 1) continue;
    const top = node.getBoundingClientRect().top - containerRect.top + scrollTop;
    const existing = seen.get(line);
    if (existing === undefined || top < existing) {
      seen.set(line, top);
    }
  }

  return Array.from(seen.entries())
    .map(([line, top]) => ({ line, top }))
    .sort((a, b) => a.line - b.line);
}

/**
 * Binary searches sorted anchors for the largest index `i` where `getKey(anchors[i]) <= target`.
 */
function findBracketIndex(
  anchors: LineAnchor[],
  target: number,
  getKey: (a: LineAnchor) => number
): number {
  let lo = 0;
  let hi = anchors.length - 1;
  let ans = 0;
  while (lo <= hi) {
    const mid = (lo + hi) >>> 1;
    if (getKey(anchors[mid]) <= target) {
      ans = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return ans;
}

/**
 * Computes the target scrollTop in the preview container for a fractional 1-based editor line.
 */
export function computePreviewScrollTop(
  previewContainer: HTMLElement,
  editorLine: number,
  totalLines: number,
  cachedAnchors?: LineAnchor[]
): number {
  const maxScroll = Math.max(0, previewContainer.scrollHeight - previewContainer.clientHeight);
  if (maxScroll === 0) return 0;
  if (editorLine <= 1) return 0;

  const anchors = cachedAnchors ?? collectLineAnchors(previewContainer);
  if (anchors.length === 0) {
    const ratio = Math.min(1, Math.max(0, (editorLine - 1) / Math.max(1, totalLines - 1)));
    return ratio * maxScroll;
  }

  // Before first anchor
  if (editorLine <= anchors[0].line) {
    const ratio = (editorLine - 1) / Math.max(1, anchors[0].line - 1);
    return Math.max(0, Math.min(maxScroll, ratio * anchors[0].top));
  }

  const last = anchors[anchors.length - 1];
  if (editorLine >= last.line) {
    const remainingLines = Math.max(1, totalLines - last.line);
    const frac = Math.min(1, (editorLine - last.line) / remainingLines);
    return Math.max(0, Math.min(maxScroll, last.top + frac * (maxScroll - last.top)));
  }

  // O(log N) lookup between two bracketing anchors (linear interpolation)
  const idx = findBracketIndex(anchors, editorLine, (a) => a.line);
  const curr = anchors[idx];
  const next = anchors[Math.min(anchors.length - 1, idx + 1)];
  const span = Math.max(1, next.line - curr.line);
  const frac = (editorLine - curr.line) / span;
  return Math.max(0, Math.min(maxScroll, curr.top + frac * (next.top - curr.top)));
}

/**
 * Computes the fractional 1-based source line corresponding to the preview's current scrollTop.
 */
export function computeEditorLineFromPreview(
  previewContainer: HTMLElement,
  totalLines: number,
  cachedAnchors?: LineAnchor[]
): number {
  const maxScroll = Math.max(0, previewContainer.scrollHeight - previewContainer.clientHeight);
  const scrollTop = previewContainer.scrollTop;
  if (maxScroll === 0 || scrollTop <= 0) return 1;

  const anchors = cachedAnchors ?? collectLineAnchors(previewContainer);
  if (anchors.length === 0) {
    const ratio = Math.min(1, Math.max(0, scrollTop / maxScroll));
    return 1 + ratio * Math.max(0, totalLines - 1);
  }

  if (scrollTop <= anchors[0].top) {
    const ratio = anchors[0].top > 0 ? scrollTop / anchors[0].top : 0;
    return 1 + ratio * Math.max(0, anchors[0].line - 1);
  }

  const last = anchors[anchors.length - 1];
  if (scrollTop >= last.top) {
    const remainingScroll = Math.max(1, maxScroll - last.top);
    const frac = Math.min(1, (scrollTop - last.top) / remainingScroll);
    return last.line + frac * Math.max(0, totalLines - last.line);
  }

  const idx = findBracketIndex(anchors, scrollTop, (a) => a.top);
  const curr = anchors[idx];
  const next = anchors[Math.min(anchors.length - 1, idx + 1)];
  const span = Math.max(1, next.top - curr.top);
  const frac = (scrollTop - curr.top) / span;
  return curr.line + frac * (next.line - curr.line);
}
