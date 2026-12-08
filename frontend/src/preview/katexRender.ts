import katex from 'katex';

/**
 * Renders all Goldmark-emitted LaTeX math placeholders inside `container` using KaTeX.
 * Goldmark outputs HTML-escaped LaTeX inside `.math-block` and `.math-inline` elements,
 * so reading `el.textContent` yields the exact raw formula safely without XSS risk.
 */
export function renderMathInContainer(container: HTMLElement): void {
  const blocks = container.querySelectorAll<HTMLElement>('.math-block');
  for (const el of blocks) {
    const tex = (el.textContent ?? '').trim();
    if (!tex) continue;
    try {
      katex.render(tex, el, {
        displayMode: true,
        throwOnError: false,
        strict: 'ignore',
        trust: false,
      });
    } catch {
      el.classList.add('math-error');
    }
  }

  const inlines = container.querySelectorAll<HTMLElement>('.math-inline');
  for (const el of inlines) {
    const tex = (el.textContent ?? '').trim();
    if (!tex) continue;
    const displayMode = el.dataset.display === 'true';
    try {
      katex.render(tex, el, {
        displayMode,
        throwOnError: false,
        strict: 'ignore',
        trust: false,
      });
    } catch {
      el.classList.add('math-error');
    }
  }
}
