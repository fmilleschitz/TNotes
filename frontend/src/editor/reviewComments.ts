import { RangeSetBuilder, StateEffect, StateField, type Extension } from '@codemirror/state';
import {
  Decoration,
  type DecorationSet,
  EditorView,
  GutterMarker,
  WidgetType,
  gutter,
} from '@codemirror/view';
import type { ReviewComment } from '../lib/types';

export const setReviewCommentsEffect = StateEffect.define<ReviewComment[]>();

class ReviewGutterMarker extends GutterMarker {
  readonly count: number;
  constructor(count: number) {
    super();
    this.count = count;
  }

  eq(other: ReviewGutterMarker): boolean {
    return this.count === other.count;
  }

  toDOM(): HTMLElement {
    const el = document.createElement('span');
    el.className = 'cm-review-gutter-badge';
    el.title = `${this.count} review comment${this.count === 1 ? '' : 's'} on this line`;
    el.textContent = this.count > 1 ? `💬${this.count}` : '💬';
    return el;
  }
}

class ReviewThreadWidget extends WidgetType {
  readonly line: number;
  readonly comments: ReviewComment[];

  constructor(line: number, comments: ReviewComment[]) {
    super();
    this.line = line;
    this.comments = comments;
  }

  eq(other: ReviewThreadWidget): boolean {
    if (this.line !== other.line || this.comments.length !== other.comments.length) {
      return false;
    }
    for (let i = 0; i < this.comments.length; i++) {
      if (
        this.comments[i].id !== other.comments[i].id ||
        this.comments[i].body !== other.comments[i].body ||
        this.comments[i].resolved !== other.comments[i].resolved
      ) {
        return false;
      }
    }
    return true;
  }

  toDOM(): HTMLElement {
    const wrapper = document.createElement('div');
    wrapper.className = 'cm-review-thread';

    const header = document.createElement('div');
    header.className = 'cm-review-thread-header';
    header.textContent = `Review Thread · Line ${this.line} (${this.comments.length})`;
    wrapper.appendChild(header);

    for (const c of this.comments) {
      const card = document.createElement('div');
      card.className = c.resolved ? 'cm-review-comment resolved' : 'cm-review-comment';

      const meta = document.createElement('div');
      meta.className = 'cm-review-comment-meta';

      const author = document.createElement('span');
      author.className = 'cm-review-author';
      author.textContent = `@${c.author || 'reviewer'}`;
      meta.appendChild(author);

      if (c.resolved) {
        const pill = document.createElement('span');
        pill.className = 'cm-review-pill';
        pill.textContent = 'Resolved';
        meta.appendChild(pill);
      }

      if (c.createdAt) {
        const ts = document.createElement('span');
        ts.className = 'cm-review-date';
        ts.textContent = c.createdAt.slice(0, 10);
        meta.appendChild(ts);
      }

      const body = document.createElement('div');
      body.className = 'cm-review-body';
      body.textContent = c.body;

      card.appendChild(meta);
      card.appendChild(body);
      wrapper.appendChild(card);
    }

    return wrapper;
  }

  ignoreEvent(): boolean {
    return true;
  }
}

interface AnchoredComment {
  comment: ReviewComment;
  pos: number;
}

function groupByCurrentLine(
  doc: EditorView['state']['doc'],
  anchored: AnchoredComment[]
): Map<number, ReviewComment[]> {
  const map = new Map<number, ReviewComment[]>();
  for (const item of anchored) {
    if (doc.lines === 0) continue;
    const clampedPos = Math.max(0, Math.min(doc.length, item.pos));
    const lineNo = doc.lineAt(clampedPos).number;
    const list = map.get(lineNo);
    if (list) {
      list.push(item.comment);
    } else {
      map.set(lineNo, [item.comment]);
    }
  }
  return map;
}

const reviewCommentsStateField = StateField.define<AnchoredComment[]>({
  create() {
    return [];
  },
  update(value, tr) {
    // Replace anchored comments when new PR/MR comments are loaded.
    for (const effect of tr.effects) {
      if (effect.is(setReviewCommentsEffect)) {
        const doc = tr.state.doc;
        const out: AnchoredComment[] = [];
        for (const c of effect.value) {
          if (!Number.isFinite(c.line) || c.line < 1 || c.line > doc.lines) continue;
          out.push({ comment: c, pos: doc.line(c.line).from });
        }
        return out;
      }
    }
    // Map anchor positions through document edits so inline threads track edited lines (BUG-12.8).
    if (tr.docChanged && value.length > 0) {
      return value.map((item) => ({
        comment: item.comment,
        pos: tr.changes.mapPos(item.pos, 1),
      }));
    }
    return value;
  },
});

const reviewDecorationsField = StateField.define<DecorationSet>({
  create() {
    return Decoration.none;
  },
  update(decos, tr) {
    let changed = tr.docChanged;
    for (const effect of tr.effects) {
      if (effect.is(setReviewCommentsEffect)) {
        changed = true;
      }
    }
    if (!changed) return decos;

    const anchored = tr.state.field(reviewCommentsStateField);
    if (anchored.length === 0) return Decoration.none;

    const grouped = groupByCurrentLine(tr.state.doc, anchored);
    const sortedLines = Array.from(grouped.keys()).sort((a, b) => a - b);
    const builder = new RangeSetBuilder<Decoration>();

    for (const lineNo of sortedLines) {
      if (lineNo < 1 || lineNo > tr.state.doc.lines) continue;
      const line = tr.state.doc.line(lineNo);
      const list = grouped.get(lineNo)!;
      builder.add(line.from, line.from, Decoration.line({ class: 'cm-review-commented-line' }));
      builder.add(
        line.to,
        line.to,
        Decoration.widget({
          widget: new ReviewThreadWidget(lineNo, list),
          block: true,
          side: 1,
        })
      );
    }

    return builder.finish();
  },
  provide: (field) => EditorView.decorations.from(field),
});

const reviewGutterExtension = gutter({
  class: 'cm-review-gutter',
  markers(view) {
    const anchored = view.state.field(reviewCommentsStateField, false);
    const builder = new RangeSetBuilder<GutterMarker>();
    if (!anchored || anchored.length === 0) return builder.finish();

    const grouped = groupByCurrentLine(view.state.doc, anchored);
    const sortedLines = Array.from(grouped.keys()).sort((a, b) => a - b);
    for (const lineNo of sortedLines) {
      if (lineNo < 1 || lineNo > view.state.doc.lines) continue;
      const line = view.state.doc.line(lineNo);
      builder.add(line.from, line.from, new ReviewGutterMarker(grouped.get(lineNo)!.length));
    }
    return builder.finish();
  },
  initialSpacer: () => new ReviewGutterMarker(1),
});

const reviewTheme = EditorView.baseTheme({
  '.cm-review-gutter': {
    minWidth: '22px',
    paddingRight: '4px',
  },
  '.cm-review-gutter-badge': {
    fontSize: '10px',
    color: 'var(--accent)',
    cursor: 'default',
    userSelect: 'none',
  },
  '.cm-review-commented-line': {
    backgroundColor: 'var(--accent-soft)',
  },
  '.cm-review-thread': {
    margin: '6px 16px 10px 8px',
    border: '1px solid var(--accent-border)',
    borderLeft: '3px solid var(--accent)',
    borderRadius: '8px',
    backgroundColor: 'var(--bg-panel)',
    fontFamily: 'var(--font-sans)',
    fontSize: '12px',
    lineHeight: '1.5',
    overflow: 'hidden',
    boxShadow: 'var(--shadow-card)',
  },
  '.cm-review-thread-header': {
    padding: '5px 10px',
    backgroundColor: 'var(--accent-soft)',
    borderBottom: '1px solid var(--border-subtle)',
    fontSize: '10.5px',
    fontWeight: '600',
    color: 'var(--accent)',
    letterSpacing: '0.02em',
  },
  '.cm-review-comment': {
    padding: '7px 10px',
    borderTop: '1px solid var(--border-subtle)',
  },
  '.cm-review-comment:first-of-type': {
    borderTop: 'none',
  },
  '.cm-review-comment.resolved': {
    opacity: '0.62',
  },
  '.cm-review-comment-meta': {
    display: 'flex',
    alignItems: 'center',
    gap: '8px',
    marginBottom: '3px',
  },
  '.cm-review-author': {
    fontWeight: '600',
    color: 'var(--text-heading)',
  },
  '.cm-review-pill': {
    fontSize: '10px',
    padding: '0 6px',
    borderRadius: '999px',
    backgroundColor: 'var(--success-soft)',
    color: 'var(--success)',
  },
  '.cm-review-date': {
    fontSize: '10.5px',
    color: 'var(--text-muted)',
    fontFamily: 'var(--font-mono)',
  },
  '.cm-review-body': {
    color: 'var(--text-primary)',
    whiteSpace: 'pre-wrap',
    wordBreak: 'break-word',
  },
});

export function reviewCommentsExtension(): Extension {
  return [reviewCommentsStateField, reviewDecorationsField, reviewGutterExtension, reviewTheme];
}

export function updateReviewComments(view: EditorView, comments: ReviewComment[]): void {
  view.dispatch({
    effects: setReviewCommentsEffect.of(comments),
  });
}
