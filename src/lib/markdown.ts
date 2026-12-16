import katex from 'katex';

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function renderKatex(expr: string, displayMode: boolean): string {
  try {
    return katex.renderToString(expr.trim(), {
      displayMode,
      throwOnError: false,
      strict: false,
    });
  } catch {
    return `<code class="math-err">${escapeHtml(expr)}</code>`;
  }
}

function highlightCode(code: string, lang: string): string {
  const escaped = escapeHtml(code);
  const lines = escaped.split('\n');

  return lines
    .map((line) => {
      // Comments first
      if (/^\s*(\/\/|#|--)/.test(line)) {
        return `<span class="tk-comment">${line}</span>`;
      }

      // Split out inline strings and comments safely via placeholder tokens
      const tokens: string[] = [];
      let work = line.replace(/("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`[^`]*`)/g, (m) => {
        const idx = tokens.push(`<span class="tk-str">${m}</span>`) - 1;
        return `\u0000T${idx}\u0000`;
      });

      const commentMatch = work.match(/(\/\/.*)$/);
      let trailingComment = '';
      if (commentMatch && commentMatch.index !== undefined) {
        trailingComment = `<span class="tk-comment">${commentMatch[1]}</span>`;
        work = work.slice(0, commentMatch.index);
      }

      if (lang === 'go' || lang === 'ts' || lang === 'js' || lang === 'rust') {
        work = work
          .replace(
            /\b(type|interface|struct|func|return|package|import|const|var|if|else|for|range|defer|go|select|case|export|let|async|await)\b/g,
            '<span class="tk-kw">$1</span>'
          )
          .replace(/\b(string|error|byte|int|bool|DocumentEngine|Document|void)\b/g, '<span class="tk-type">$1</span>')
          .replace(/\b([A-Z][A-Za-z0-9_]*)\s*(?=\()/g, '<span class="tk-fn">$1</span>')
          .replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="tk-num">$1</span>');
      } else if (lang === 'sql') {
        work = work.replace(
          /\b(SELECT|FROM|WHERE|FOR|UPDATE|INSERT|INTO|VALUES|ORDER|BY|LIMIT|AND|OR)\b/g,
          '<span class="tk-kw">$1</span>'
        );
      } else if (lang === 'yaml' || lang === 'yml') {
        work = work
          .replace(/^(\s*[a-zA-Z0-9_-]+)(:)/g, '<span class="tk-fn">$1</span>$2')
          .replace(/\b(true|false|null)\b/g, '<span class="tk-kw">$1</span>')
          .replace(/\b(\d+)\b/g, '<span class="tk-num">$1</span>');
      } else {
        work = work.replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="tk-num">$1</span>');
      }

      work = work.replace(/\u0000T(\d+)\u0000/g, (_, idx) => tokens[Number(idx)] ?? '');
      return work + trailingComment;
    })
    .join('\n');
}

function renderInline(text: string): string {
  const placeholders: string[] = [];

  // Protect inline code first
  let s = text.replace(/`([^`]+)`/g, (_, code) => {
    const idx = placeholders.push(`<code>${escapeHtml(code)}</code>`) - 1;
    return `\u0001P${idx}\u0001`;
  });

  // Protect inline math $...$
  s = s.replace(/\$([^$\n]+?)\$/g, (_, math) => {
    const idx = placeholders.push(`<span class="math-inline">${renderKatex(math, false)}</span>`) - 1;
    return `\u0001P${idx}\u0001`;
  });

  s = escapeHtml(s);
  s = s.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  s = s.replace(/\*([^*]+)\*/g, '<em>$1</em>');
  s = s.replace(/\[([^\]]+)\]\((https?:\/\/[^)]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>');

  return s.replace(/\u0001P(\d+)\u0001/g, (_, idx) => placeholders[Number(idx)] ?? '');
}

/**
 * Lightweight, XSS-safe Markdown + KaTeX + Syntax Highlighting renderer
 * designed specifically for the live interactive TNotes website preview.
 */
export function renderMarkdownPreview(markdown: string): string {
  const lines = markdown.replace(/\r\n/g, '\n').split('\n');
  const out: string[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];

    // Display math $$ ... $$
    if (line.trim() === '$$') {
      const startLine = i + 1;
      const mathLines: string[] = [];
      i++;
      while (i < lines.length && lines[i].trim() !== '$$') {
        mathLines.push(lines[i]);
        i++;
      }
      i++; // consume closing $$
      out.push(`<div class="math-block" data-line="${startLine}">${renderKatex(mathLines.join('\n'), true)}</div>`);
      continue;
    }

    // Fenced code blocks ```lang
    const fence = line.match(/^```(\w*)/);
    if (fence) {
      const lang = fence[1] || 'text';
      const startLine = i + 1;
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      i++; // consume closing ```
      out.push(
        `<div class="code-card" data-line="${startLine}"><div class="code-card-head"><span>${escapeHtml(
          lang
        )}</span><span>Chroma</span></div><pre><code>${highlightCode(codeLines.join('\n'), lang)}</code></pre></div>`
      );
      continue;
    }

    // Headings
    const heading = line.match(/^(#{1,3})\s+(.+)$/);
    if (heading) {
      const level = heading[1].length;
      out.push(`<h${level} data-line="${i + 1}">${renderInline(heading[2])}</h${level}>`);
      i++;
      continue;
    }

    // Blockquote
    if (line.startsWith('> ')) {
      const quoteLines: string[] = [];
      const startLine = i + 1;
      while (i < lines.length && lines[i].startsWith('> ')) {
        quoteLines.push(lines[i].slice(2));
        i++;
      }
      out.push(`<blockquote data-line="${startLine}"><p>${renderInline(quoteLines.join(' '))}</p></blockquote>`);
      continue;
    }

    // GFM Table
    if (line.includes('|') && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1])) {
      const startLine = i + 1;
      const parseRow = (r: string) =>
        r
          .trim()
          .replace(/^\|/, '')
          .replace(/\|$/, '')
          .split('|')
          .map((c) => c.trim());

      const headers = parseRow(line);
      i += 2; // skip header and separator
      const rows: string[][] = [];
      while (i < lines.length && lines[i].includes('|') && lines[i].trim() !== '') {
        rows.push(parseRow(lines[i]));
        i++;
      }

      const ths = headers.map((h) => `<th>${renderInline(h)}</th>`).join('');
      const trs = rows
        .map((r) => `<tr>${r.map((c) => `<td>${renderInline(c)}</td>`).join('')}</tr>`)
        .join('');
      out.push(`<table data-line="${startLine}"><thead><tr>${ths}</tr></thead><tbody>${trs}</tbody></table>`);
      continue;
    }

    // Task / Bullet list
    if (/^\s*[-*]\s+/.test(line)) {
      const startLine = i + 1;
      const items: string[] = [];
      while (i < lines.length && /^\s*[-*]\s+/.test(lines[i])) {
        const raw = lines[i].replace(/^\s*[-*]\s+/, '');
        const task = raw.match(/^\[(x| )\]\s+(.*)$/i);
        if (task) {
          const checked = task[1].toLowerCase() === 'x';
          items.push(
            `<li class="task-item"><span class="task-box ${checked ? 'checked' : ''}">${
              checked ? '✓' : ''
            }</span><span>${renderInline(task[2])}</span></li>`
          );
        } else {
          items.push(`<li>${renderInline(raw)}</li>`);
        }
        i++;
      }
      out.push(`<ul data-line="${startLine}">${items.join('')}</ul>`);
      continue;
    }

    // Empty line
    if (line.trim() === '') {
      i++;
      continue;
    }

    // Paragraph
    const startLine = i + 1;
    const pLines: string[] = [line];
    i++;
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !lines[i].startsWith('#') &&
      !lines[i].startsWith('```') &&
      !lines[i].startsWith('> ') &&
      lines[i].trim() !== '$$' &&
      !/^\s*[-*]\s+/.test(lines[i])
    ) {
      pLines.push(lines[i]);
      i++;
    }
    out.push(`<p data-line="${startLine}">${renderInline(pLines.join(' '))}</p>`);
  }

  return out.join('\n');
}
