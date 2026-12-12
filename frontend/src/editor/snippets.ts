import {
  snippet as cmSnippet,
  snippetCompletion,
  type Completion,
  type CompletionContext,
  type CompletionResult,
  type CompletionSource,
} from '@codemirror/autocomplete';
import type { EditorView } from '@codemirror/view';
import type { Snippet } from '../lib/types';

/**
 * Converts standard snippet placeholder syntax (`$1`, `$2`, `$0`, `${1:default}`)
 * into CodeMirror 6's native `snippet()` template syntax (`${1}`, `${2}`, `${}`, `${1:default}`).
 *
 * - Escaped backslashes (`\\`) are preserved cleanly so `\\$1` yields `\\${1}`.
 * - Escaped dollars (`\$1`, `\${foo}`) are preserved literally.
 * - Non-numeric `${var}` (JS template literals / Bash) and `#{expr}` (Ruby / SCSS) are
 *   brace-escaped (`$\{var}`, `#\{expr}`) so CodeMirror's `Snippet.parse` renders them literally (BUG-12.7).
 */
export function toCodeMirrorTemplate(body: string): string {
  let out = '';
  let i = 0;
  while (i < body.length) {
    // Handle escaped sequences first so `\\$1` does not swallow the `$1` tab stop.
    if (body[i] === '\\' && i + 1 < body.length) {
      const next = body[i + 1];
      if (next === '\\') {
        out += '\\\\';
        i += 2;
        continue;
      }
      if (next === '$') {
        if (i + 2 < body.length && body[i + 2] === '{') {
          out += '$\\{';
          i += 3;
        } else {
          out += '$';
          i += 2;
        }
        continue;
      }
      if (next === '#') {
        if (i + 2 < body.length && body[i + 2] === '{') {
          out += '#\\{';
          i += 3;
        } else {
          out += '#';
          i += 2;
        }
        continue;
      }
    }

    // Escape literal `#{...}` so CodeMirror's `[#$]\{` matcher does not turn it into a placeholder.
    if (body[i] === '#' && body[i + 1] === '{') {
      out += '#\\{';
      i += 2;
      continue;
    }

    if (body[i] === '$') {
      // ${0} -> ${} (final Tab-stop in CodeMirror)
      if (body.startsWith('${0}', i)) {
        out += '${}';
        i += 4;
        continue;
      }

      // Numeric placeholder `${N}` or `${N:default}` -> pass through as CodeMirror placeholder.
      if (body[i + 1] === '{') {
        const numericMatch = /^\$\{(\d+)(?::((?:\\[{}]|[^{}])*))?\}/.exec(body.slice(i));
        if (numericMatch) {
          const num = numericMatch[1];
          const def = numericMatch[2];
          if (num === '0' && def === undefined) {
            out += '${}';
          } else {
            out += numericMatch[0];
          }
          i += numericMatch[0].length;
          continue;
        }

        // Non-numeric `${foo}` (JS template literal / Bash var): escape `{` for CodeMirror.
        out += '$\\{';
        i += 2;
        continue;
      }

      // Shorthand $0, $1, $2... -> ${} or ${N}
      const match = /^\$(\d+)/.exec(body.slice(i));
      if (match) {
        const num = match[1];
        out += num === '0' ? '${}' : `\${${num}}`;
        i += match[0].length;
        continue;
      }
    }

    out += body[i];
    i++;
  }
  return out;
}

function fileLanguageKey(filePath: string): string {
  const lower = filePath.toLowerCase();
  const ext = lower.includes('.') ? lower.slice(lower.lastIndexOf('.') + 1) : '';
  switch (ext) {
    case 'md':
    case 'markdown':
    case 'mdown':
    case 'mdx':
    case '':
      return 'markdown';
    case 'ts':
    case 'tsx':
      return 'typescript';
    case 'js':
    case 'jsx':
      return 'javascript';
    case 'py':
      return 'python';
    case 'rs':
      return 'rust';
    case 'yml':
      return 'yaml';
    default:
      return ext;
  }
}

function snippetRelevanceBoost(snippet: Snippet, fileLang: string): number {
  const lang = (snippet.language || 'any').toLowerCase();
  if (lang === fileLang) return 40;
  if (lang === 'any') return 25;
  if (fileLang === 'markdown') {
    // Technical Markdown documents frequently embed Go/SQL/TS/etc. snippets inside code blocks.
    return 15;
  }
  return 0;
}

/**
 * Creates a dynamic CodeMirror 6 CompletionSource backed by live TNotes snippets.
 * Triggers immediately as the user types snippet prefixes such as `!http`, `!table`, `!note`.
 */
export function createSnippetCompletionSource(
  getSnippets: () => Snippet[],
  getFilePath: () => string
): CompletionSource {
  return (context: CompletionContext): CompletionResult | null => {
    const snippets = getSnippets();
    if (snippets.length === 0) return null;

    // Match trigger prefixes including leading punctuation like `!`, `@`, `/`, `:`.
    const token = context.matchBefore(/[!@/:a-zA-Z0-9_-]+/);
    if (!token && !context.explicit) return null;

    const typed = token ? token.text.toLowerCase() : '';
    if (!context.explicit && typed.length === 0) return null;

    const fileLang = fileLanguageKey(getFilePath());

    // Filter snippets whose trigger starts with or includes what the user typed.
    const matched = snippets.filter((s) => {
      const trig = s.trigger.toLowerCase();
      if (context.explicit && typed === '') return true;
      return trig.startsWith(typed) || (typed.length >= 2 && trig.includes(typed));
    });

    if (matched.length === 0) return null;

    // When not explicitly invoked (Ctrl+Space), only pop up automatically if the user
    // started a non-alphanumeric trigger (e.g. `!`) or matched at least 2 characters of a trigger.
    if (!context.explicit && !/^[!@/:]/.test(typed) && typed.length < 2) {
      return null;
    }

    const options: Completion[] = matched.map((s) => {
      const template = toCodeMirrorTemplate(s.body);
      const scopeTag = s.scope === 'workspace' ? 'Team' : 'User';
      const detail = `${s.title} (${s.language || 'any'} · ${scopeTag})`;
      return snippetCompletion(template, {
        label: s.trigger,
        detail,
        info: s.description || s.body,
        type: 'snippet',
        boost: snippetRelevanceBoost(s, fileLang) + (s.trigger.toLowerCase().startsWith(typed) ? 10 : 0),
      });
    });

    return {
      from: token ? token.from : context.pos,
      options,
      validFor: /^[!@/:a-zA-Z0-9_-]*$/,
    };
  };
}

/**
 * Expands a snippet directly at the active cursor selection in CodeMirror with live Tab-stops.
 */
export function expandSnippetInView(view: EditorView, snippet: Snippet): void {
  const { from, to } = view.state.selection.main;
  const apply = cmSnippet(toCodeMirrorTemplate(snippet.body));
  apply(view, null, from, to);
  view.focus();
}
