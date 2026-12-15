/// <reference types="vite/client" />

type KatexModule = typeof import('katex').default;

let katexLoader: Promise<KatexModule> | null = null;
const MAX_FORMULA_CACHE = 256;
const formulaCache = new Map<string, string>();

async function loadKatex(): Promise<KatexModule> {
  if (!katexLoader) {
    katexLoader = Promise.all([
      import('katex'),
      import('katex/dist/katex.min.css'),
    ]).then(([mod]) => mod.default);
  }
  return katexLoader;
}

function renderFormulaCached(katex: KatexModule, tex: string, displayMode: boolean): string {
  const key = `${displayMode ? 'D' : 'I'}:${tex}`;
  const cached = formulaCache.get(key);
  if (cached !== undefined) {
    // Refresh LRU order.
    formulaCache.delete(key);
    formulaCache.set(key, cached);
    return cached;
  }
  const html = katex.renderToString(tex, {
    displayMode,
    throwOnError: false,
    strict: 'ignore',
    trust: false,
  });
  formulaCache.set(key, html);
  if (formulaCache.size > MAX_FORMULA_CACHE) {
    const oldest = formulaCache.keys().next().value;
    if (oldest !== undefined) formulaCache.delete(oldest);
  }
  return html;
}

/**
 * Lazily loads KaTeX (+ CSS) only when math placeholders are present, and caches rendered HTML
 * per formula so live typing never re-parses unchanged LaTeX equations.
 */
export async function renderMathInContainer(container: ParentNode): Promise<boolean> {
  const nodes = container.querySelectorAll<HTMLElement>('.math-block, .math-inline');
  if (nodes.length === 0) return false;

  const katex = await loadKatex();
  for (const el of nodes) {
    const tex = (el.textContent ?? '').trim();
    if (!tex) continue;
    const displayMode = el.classList.contains('math-block') || el.dataset.display === 'true';
    try {
      el.innerHTML = renderFormulaCached(katex, tex, displayMode);
    } catch {
      el.classList.add('math-error');
    }
  }
  return true;
}
