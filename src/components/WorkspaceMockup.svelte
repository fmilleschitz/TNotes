<script lang="ts">
  import {
    DEMO_CODE_NOTES,
    DEMO_SNIPPETS,
    INITIAL_EDITOR_DOC,
    MATH_SNIPPET_INSERT,
  } from '../data/content';
  import { THEME_PRESETS, getTheme, themeStyleVars } from '../data/themes';
  import { renderMarkdownPreview } from '../lib/markdown';
  import Icons from './Icons.svelte';

  interface Props {
    activeThemeId: string;
    onSelectTheme: (id: string) => void;
  }

  let { activeThemeId, onSelectTheme }: Props = $props();

  type WorkspaceTab = 'editor' | 'diff' | 'notes';
  let activeTab = $state<WorkspaceTab>('editor');
  let markdownSource = $state(INITIAL_EDITOR_DOC);
  let snippetInserted = $state(false);
  let splitPercent = $state(49);
  let draggingSplit = $state(false);
  let splitContainer: HTMLDivElement | undefined = $state();

  let prResolved = $state(false);

  let noteQuery = $state('');
  let selectedTag = $state('all');
  let copiedNoteId = $state<string | null>(null);

  const quickThemes = [
    'midnight',
    'catppuccin-mocha',
    'tokyo-night',
    'dracula',
    'gruvbox-dark',
    'github-light',
    'rose-pine-dawn',
  ];

  let activeTheme = $derived(getTheme(activeThemeId));
  let scopedVars = $derived(themeStyleVars(activeTheme));
  let renderedPreview = $derived(renderMarkdownPreview(markdownSource));
  let lineNumbers = $derived(
    Array.from({ length: Math.max(18, markdownSource.split('\n').length) }, (_, idx) => idx + 1)
  );
  let wordCount = $derived(markdownSource.trim().split(/\s+/).filter(Boolean).length);

  let noteTags = ['all', 'go', 'sql', 'katex', 'wails', 'security'];
  let filteredNotes = $derived.by(() => {
    const q = noteQuery.trim().toLowerCase();
    return DEMO_CODE_NOTES.filter((note) => {
      const tagOk = selectedTag === 'all' || note.tags.includes(selectedTag);
      const textOk =
        !q ||
        note.title.toLowerCase().includes(q) ||
        note.code.toLowerCase().includes(q) ||
        note.tags.some((t) => t.toLowerCase().includes(q));
      return tagOk && textOk;
    });
  });

  function toggleMathSnippet() {
    if (!snippetInserted) {
      markdownSource = markdownSource.trimEnd() + '\n' + MATH_SNIPPET_INSERT;
      snippetInserted = true;
    } else {
      markdownSource = INITIAL_EDITOR_DOC;
      snippetInserted = false;
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (!draggingSplit || !splitContainer) return;
    const rect = splitContainer.getBoundingClientRect();
    if (rect.width <= 0) return;
    const pct = ((e.clientX - rect.left) / rect.width) * 100;
    splitPercent = Math.max(30, Math.min(70, pct));
  }

  function stopDrag() {
    draggingSplit = false;
  }

  async function copyNote(id: string, code: string) {
    try {
      await navigator.clipboard.writeText(code);
    } catch {
      // Visual confirmation even if clipboard API is unavailable
    }
    copiedNoteId = id;
    setTimeout(() => {
      if (copiedNoteId === id) copiedNoteId = null;
    }, 1600);
  }
</script>

<svelte:window onpointermove={handlePointerMove} onpointerup={stopDrag} />

<div class="window-frame" style={scopedVars}>
  <div class="titlebar">
    <div class="window-dots" aria-hidden="true">
      <span class="dot red"></span>
      <span class="dot yellow"></span>
      <span class="dot green"></span>
    </div>

    <div class="titlebar-center">
      <span class="app-title">TNotes</span>
      <span class="workspace-crumb">docs/architecture.md</span>
    </div>

    <div class="theme-switcher" role="group" aria-label="Switch preview color scheme">
      {#each quickThemes as tid}
        {@const preset = THEME_PRESETS.find((t) => t.id === tid)}
        {#if preset}
          <button
            type="button"
            class="swatch-dot"
            class:active={activeThemeId === preset.id}
            title={`Switch to ${preset.name}`}
            aria-label={`Switch preview theme to ${preset.name}`}
            style={`--sw-bg: ${preset.editor}; --sw-acc: ${preset.accent};`}
            onclick={() => onSelectTheme(preset.id)}
          ></button>
        {/if}
      {/each}
    </div>
  </div>

  <div class="shell-body" class:resizing={draggingSplit}>
    <aside class="activity-rail" aria-label="Workspace views">
      <button
        type="button"
        class="rail-btn"
        class:active={activeTab === 'editor'}
        title="Files and live preview"
        onclick={() => (activeTab = 'editor')}
      >
        <Icons name="folder" size={16} />
      </button>
      <button
        type="button"
        class="rail-btn"
        class:active={activeTab === 'diff'}
        title="Git diff and pull request reviews"
        onclick={() => (activeTab = 'diff')}
      >
        <Icons name="git-branch" size={16} />
        <span class="rail-badge">3</span>
      </button>
      <button
        type="button"
        class="rail-btn"
        class:active={activeTab === 'notes'}
        title="Code notes and snippets"
        onclick={() => (activeTab = 'notes')}
      >
        <Icons name="notes" size={16} />
      </button>
      <div class="rail-spacer"></div>
      <a href="#themes" class="rail-btn" title="Browse all 14 color schemes">
        <Icons name="palette" size={16} />
      </a>
    </aside>

    <aside class="mini-sidebar">
      <div class="sidebar-head">
        <span>Workspace</span>
        <span class="sidebar-tag">.doceditor</span>
      </div>
      <div class="tree-list">
        <button
          type="button"
          class="tree-item"
          class:active={activeTab === 'editor'}
          onclick={() => (activeTab = 'editor')}
        >
          <Icons name="file-text" size={13} />
          <span>architecture.md</span>
          <span class="dirty-dot" title="Unsaved edits"></span>
        </button>
        <button
          type="button"
          class="tree-item"
          class:active={activeTab === 'diff'}
          onclick={() => (activeTab = 'diff')}
        >
          <Icons name="git-pr" size={13} />
          <span>markdown.go</span>
          <span class="git-m">M</span>
        </button>
        <button
          type="button"
          class="tree-item"
          class:active={activeTab === 'notes'}
          onclick={() => (activeTab = 'notes')}
        >
          <Icons name="notes" size={13} />
          <span>fts5-notes.db</span>
        </button>

        <div class="tree-group-label">.doceditor/</div>
        <div class="tree-item static">
          <Icons name="sliders" size={13} />
          <span>config.yaml</span>
        </div>
        <div class="tree-item static">
          <Icons name="snippets" size={13} />
          <span>snippets/adr.md</span>
        </div>
        <div class="tree-item static">
          <Icons name="export" size={13} />
          <span>team-print.css</span>
        </div>
      </div>

      <div class="sidebar-footer">
        <div class="sync-pill">
          <span class="live-dot"></span>
          <span>Watching files</span>
        </div>
      </div>
    </aside>

    <div class="main-pane">
      <div class="tabbar" role="tablist" aria-label="Workspace specimen tabs">
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'editor'}
          class="tab"
          class:active={activeTab === 'editor'}
          onclick={() => (activeTab = 'editor')}
        >
          <Icons name="file-text" size={13} />
          <span>architecture.md</span>
        </button>

        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'diff'}
          class="tab"
          class:active={activeTab === 'diff'}
          onclick={() => (activeTab = 'diff')}
        >
          <Icons name="git-pr" size={13} />
          <span>Git diff (PR #42)</span>
        </button>

        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'notes'}
          class="tab"
          class:active={activeTab === 'notes'}
          onclick={() => (activeTab = 'notes')}
        >
          <Icons name="notes" size={13} />
          <span>Code notes &amp; snippets</span>
        </button>

        <div class="tabbar-actions">
          {#if activeTab === 'editor'}
            <button type="button" class="mini-action-btn" onclick={toggleMathSnippet}>
              <span>{snippetInserted ? 'Reset document' : 'Insert !math'}</span>
            </button>
          {/if}
        </div>
      </div>

      {#if activeTab === 'editor'}
        <div class="split-workspace" bind:this={splitContainer}>
          <div class="editor-half" style={`flex: 0 0 ${splitPercent}%`}>
            <div class="pane-caption">
              <span>CodeMirror 6 (editable)</span>
              <span class="caption-badge">Markdown</span>
            </div>
            <div class="editor-surface">
              <div class="gutter" aria-hidden="true">
                {#each lineNumbers as ln}
                  <span>{ln}</span>
                {/each}
              </div>
              <textarea
                class="code-textarea"
                bind:value={markdownSource}
                spellcheck="false"
                aria-label="Live Markdown and KaTeX editor"
              ></textarea>
            </div>
          </div>

          <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
          <div
            class="split-handle"
            role="separator"
            aria-orientation="vertical"
            title="Drag to resize editor and preview"
            onpointerdown={() => (draggingSplit = true)}
          ></div>

          <div class="preview-half">
            <div class="pane-caption">
              <span>Goldmark + KaTeX preview</span>
              <span class="caption-badge accent">Scroll sync on</span>
            </div>
            <div class="preview-surface md-live">
              {@html renderedPreview}
            </div>
          </div>
        </div>
      {:else if activeTab === 'diff'}
        <div class="diff-workspace">
          <div class="diff-bar">
            <div class="diff-meta">
              <span class="diff-badge">@codemirror/merge</span>
              <span class="diff-file">internal/renderer/markdown.go</span>
              <span class="diff-stats">
                <span class="add">+14</span>
                <span class="del">-4</span>
              </span>
            </div>
            <span class="pr-chip">GitHub PR #42</span>
          </div>

          <div class="diff-grid">
            <div class="diff-col">
              <div class="diff-col-head">HEAD (main)</div>
              <div class="diff-lines">
                <div class="dline"><span class="ln">19</span><code>func NewMarkdownEngine() *MarkdownEngine &#123;</code></div>
                <div class="dline"><span class="ln">20</span><code>  md := goldmark.New(</code></div>
                <div class="dline del"><span class="ln">21</span><code>-   goldmark.WithExtensions(extension.GFM),</code></div>
                <div class="dline del"><span class="ln">22</span><code>-   goldmark.WithRendererOptions(html.WithUnsafe()),</code></div>
                <div class="dline"><span class="ln">23</span><code>  )</code></div>
                <div class="dline"><span class="ln">24</span><code>  return &amp;MarkdownEngine&#123;md: md&#125;</code></div>
                <div class="dline"><span class="ln">25</span><code>&#125;</code></div>
              </div>
            </div>

            <div class="diff-col">
              <div class="diff-col-head">Working tree (feat/safe-katex-sync)</div>
              <div class="diff-lines">
                <div class="dline"><span class="ln">19</span><code>func NewMarkdownEngine() *MarkdownEngine &#123;</code></div>
                <div class="dline"><span class="ln">20</span><code>  md := goldmark.New(</code></div>
                <div class="dline add"><span class="ln">21</span><code>+   goldmark.WithExtensions(extension.GFM, NewMathExt()),</code></div>
                <div class="dline add"><span class="ln">22</span><code>+   goldmark.WithParserOptions(parser.WithAutoHeadingID()),</code></div>
                <div class="dline add"><span class="ln">23</span><code>+   // Raw unsafe HTML remains disabled in preview</code></div>
                <div class="dline add"><span class="ln">24</span><code>+   goldmark.WithASTTransformers(dataLineTransformer()),</code></div>
                <div class="dline"><span class="ln">25</span><code>  )</code></div>
                <div class="dline"><span class="ln">26</span><code>  return &amp;MarkdownEngine&#123;md: md&#125;</code></div>
              </div>

              <div class="inline-thread" class:resolved={prResolved}>
                <div class="thread-head">
                  <div class="reviewer">
                    <span class="avatar">FM</span>
                    <strong>fmilleschitz</strong>
                    <span class="thread-meta">Line 24 (GitHub review)</span>
                  </div>
                  <button
                    type="button"
                    class="resolve-btn"
                    onclick={() => (prResolved = !prResolved)}
                  >
                    <Icons name="check" size={12} />
                    <span>{prResolved ? 'Resolved' : 'Resolve thread'}</span>
                  </button>
                </div>
                <p class="thread-body">
                  Injecting <code>data-line</code> in the Goldmark AST keeps editor and preview
                  scroll positions aligned even across tall KaTeX display formulas.
                </p>
              </div>
            </div>
          </div>
        </div>
      {:else}
        <div class="notes-workspace">
          <div class="notes-col">
            <div class="notes-toolbar">
              <div class="search-box">
                <Icons name="search" size={13} />
                <input
                  type="text"
                  bind:value={noteQuery}
                  placeholder="Filter notes by title, code, or tag (try sql, ed25519, wails)..."
                  aria-label="Search code notes"
                />
              </div>
              <div class="tag-pills">
                {#each noteTags as tag}
                  <button
                    type="button"
                    class="tag-pill"
                    class:active={selectedTag === tag}
                    onclick={() => (selectedTag = tag)}
                  >
                    {tag}
                  </button>
                {/each}
              </div>
            </div>

            <div class="notes-grid">
              {#each filteredNotes as note (note.id)}
                <div class="note-card">
                  <div class="note-head">
                    <div class="note-title-row">
                      {#if note.pinned}
                        <span class="pin-icon" title="Pinned note"><Icons name="pin" size={11} /></span>
                      {/if}
                      <span class="note-title">{note.title}</span>
                    </div>
                    <span class="bm25">{note.rank}</span>
                  </div>
                  <pre class="note-code"><code>{note.code}</code></pre>
                  <div class="note-foot">
                    <div class="note-tags">
                      <span class="lang-chip">{note.language}</span>
                      {#each note.tags as t}
                        <span class="mini-tag">{t}</span>
                      {/each}
                    </div>
                    <button
                      type="button"
                      class="copy-mini"
                      onclick={() => copyNote(note.id, note.code)}
                    >
                      <Icons name={copiedNoteId === note.id ? 'check' : 'copy'} size={12} />
                      <span>{copiedNoteId === note.id ? 'Copied' : 'Copy'}</span>
                    </button>
                  </div>
                </div>
              {/each}
            </div>
          </div>

          <div class="snippets-side">
            <div class="snippets-head">
              <span>Tab-stop snippets</span>
              <span class="caption-badge">.yaml / .md</span>
            </div>
            {#each DEMO_SNIPPETS as snip}
              <div class="snip-card">
                <div class="snip-top">
                  <code class="snip-trigger">{snip.trigger}</code>
                  <span class="snip-scope">{snip.scope} ({snip.format})</span>
                </div>
                <div class="snip-name">{snip.title}</div>
                <div class="snip-stops">
                  {#each snip.stops as stop}
                    <span class="stop-chip">{stop}</span>
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  </div>

  <div class="statusbar">
    <div class="sb-left">
      <span class="sb-item strong">tnotes-docs</span>
      <span class="sb-pill"><Icons name="git-branch" size={11} /> main ↑2</span>
      <span class="sb-pill accent">PR #42</span>
      <span class="sb-muted hide-sm">docs/architecture.md</span>
    </div>
    <div class="sb-right">
      <span class="sb-muted hide-sm">{wordCount} words</span>
      <span class="sb-pill">{activeTheme.name}</span>
      <span class="sb-pill success">Sync on</span>
    </div>
  </div>
</div>

<style>
  .window-frame {
    width: 100%;
    max-width: 100%;
    min-width: 0;
    border-radius: 14px;
    overflow: hidden;
    background: var(--t-app);
    color: var(--t-text);
    border: 1px solid #2b354b;
    box-shadow:
      0 28px 72px -20px rgba(0, 0, 0, 0.75),
      0 0 0 1px rgba(255, 255, 255, 0.04) inset;
    transition:
      background-color 0.28s ease,
      color 0.28s ease;
  }

  .titlebar {
    height: 40px;
    padding: 0 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    background: var(--t-rail);
    border-bottom: 1px solid var(--t-border);
    user-select: none;
  }

  .window-dots {
    display: flex;
    align-items: center;
    gap: 7px;
  }

  .dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
  .dot.red { background: #ef4444; opacity: 0.82; }
  .dot.yellow { background: #f59e0b; opacity: 0.82; }
  .dot.green { background: #10b981; opacity: 0.82; }

  .titlebar-center {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    min-width: 0;
    flex: 1;
    font-size: 12px;
    color: var(--t-secondary);
    overflow: hidden;
    white-space: nowrap;
  }

  .app-title {
    font-weight: 600;
    color: var(--t-heading);
  }

  .workspace-crumb {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--t-muted);
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .theme-switcher {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .swatch-dot {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    padding: 0;
    border: 2px solid var(--sw-acc);
    background: var(--sw-bg);
    cursor: pointer;
    transition: transform 0.16s ease, box-shadow 0.16s ease;
  }

  .swatch-dot:hover {
    transform: scale(1.18);
  }

  .swatch-dot.active {
    transform: scale(1.18);
    box-shadow: 0 0 0 2px var(--t-rail), 0 0 0 3.5px var(--sw-acc);
  }

  .shell-body {
    display: flex;
    height: 500px;
    text-align: left;
  }

  .shell-body.resizing {
    user-select: none;
    cursor: col-resize;
  }

  .activity-rail {
    width: 44px;
    flex-shrink: 0;
    background: var(--t-rail);
    border-right: 1px solid var(--t-border);
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 10px 0;
    gap: 6px;
  }

  .rail-btn {
    position: relative;
    width: 32px;
    height: 32px;
    border-radius: 7px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--t-muted);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: color 0.14s ease, background-color 0.14s ease, border-color 0.14s ease;
  }

  .rail-btn:hover {
    color: var(--t-heading);
    background: var(--t-hover);
  }

  .rail-btn.active {
    color: var(--t-accent);
    background: var(--t-accent-soft);
    border-color: var(--t-accent-border);
  }

  .rail-badge {
    position: absolute;
    top: 2px;
    right: 2px;
    min-width: 14px;
    height: 14px;
    padding: 0 3px;
    border-radius: 999px;
    font-size: 9px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: var(--t-accent);
    color: var(--t-on-accent);
  }

  .rail-spacer {
    flex: 1;
  }

  .mini-sidebar {
    width: 192px;
    flex-shrink: 0;
    background: var(--t-sidebar);
    border-right: 1px solid var(--t-border);
    display: flex;
    flex-direction: column;
    padding: 10px 8px;
  }

  .sidebar-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 2px 6px 8px 6px;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--t-secondary);
  }

  .sidebar-tag {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--t-accent);
    background: var(--t-accent-soft);
    padding: 1px 6px;
    border-radius: 4px;
  }

  .tree-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
  }

  .tree-group-label {
    margin: 12px 6px 4px 6px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--t-muted);
  }

  .tree-item {
    display: flex;
    align-items: center;
    gap: 7px;
    width: 100%;
    padding: 6px 8px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--t-secondary);
    font-size: 12px;
    text-align: left;
    cursor: pointer;
    transition: background-color 0.14s ease, color 0.14s ease;
  }

  .tree-item:hover:not(.static) {
    background: var(--t-hover);
    color: var(--t-heading);
  }

  .tree-item.active {
    background: var(--t-accent-soft);
    color: var(--t-heading);
    font-weight: 500;
  }

  .tree-item.static {
    cursor: default;
    opacity: 0.75;
  }

  .dirty-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--t-dirty);
    margin-left: auto;
  }

  .git-m {
    margin-left: auto;
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
    color: var(--t-warning);
  }

  .sidebar-footer {
    padding-top: 8px;
    border-top: 1px solid var(--t-border);
  }

  .sync-pill {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    font-size: 11px;
    color: var(--t-muted);
    padding: 3px 6px;
  }

  .live-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--t-success);
  }

  .main-pane {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    background: var(--t-editor);
  }

  .tabbar {
    height: 38px;
    display: flex;
    align-items: center;
    gap: 3px;
    padding: 0 8px;
    background: var(--t-sidebar);
    border-bottom: 1px solid var(--t-border);
    overflow-x: auto;
  }

  .tab {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 28px;
    padding: 0 11px;
    border-radius: 6px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--t-secondary);
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 0.14s ease, color 0.14s ease, border-color 0.14s ease;
  }

  .tab:hover {
    color: var(--t-heading);
    background: var(--t-hover);
  }

  .tab.active {
    background: var(--t-editor);
    color: var(--t-heading);
    border-color: var(--t-border);
  }

  .tabbar-actions {
    margin-left: auto;
    display: flex;
    align-items: center;
  }

  .mini-action-btn {
    height: 25px;
    padding: 0 10px;
    border-radius: 5px;
    border: 1px solid var(--t-accent-border);
    background: var(--t-accent-soft);
    color: var(--t-accent);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 500;
    cursor: pointer;
    transition: filter 0.14s ease;
  }

  .mini-action-btn:hover {
    filter: brightness(1.12);
  }

  .split-workspace {
    flex: 1;
    min-height: 0;
    display: flex;
  }

  .editor-half,
  .preview-half {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }

  .preview-half {
    flex: 1;
    background: var(--t-preview);
  }

  .pane-caption {
    height: 28px;
    padding: 0 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11.5px;
    color: var(--t-muted);
    background: var(--t-panel);
    border-bottom: 1px solid var(--t-border);
    flex-shrink: 0;
  }

  .caption-badge {
    font-size: 10.5px;
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--t-hover);
    color: var(--t-secondary);
  }

  .caption-badge.accent {
    color: var(--t-accent);
    background: var(--t-accent-soft);
  }

  .editor-surface {
    flex: 1;
    min-height: 0;
    display: flex;
    overflow: auto;
    background: var(--t-editor);
  }

  .gutter {
    width: 36px;
    flex-shrink: 0;
    padding: 12px 8px 12px 0;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.65;
    color: var(--t-muted);
    opacity: 0.65;
    user-select: none;
    border-right: 1px solid var(--t-border);
  }

  .code-textarea {
    flex: 1;
    width: 100%;
    min-height: 100%;
    resize: none;
    border: none;
    outline: none;
    background: transparent;
    color: var(--t-text);
    font-family: var(--font-mono);
    font-size: 12px;
    line-height: 1.65;
    padding: 12px 14px;
    tab-size: 2;
    white-space: pre;
    overflow: auto;
  }

  .split-handle {
    width: 4px;
    flex-shrink: 0;
    cursor: col-resize;
    background: var(--t-border);
    transition: background-color 0.16s ease;
  }

  .split-handle:hover {
    background: var(--t-accent);
  }

  .preview-surface {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 16px 20px 24px 20px;
    font-size: 13px;
    line-height: 1.65;
    color: var(--t-text);
  }

  .md-live :global(h1) {
    margin: 0 0 10px 0;
    font-size: 1.32em;
    font-weight: 600;
    color: var(--t-heading);
    padding-bottom: 6px;
    border-bottom: 1px solid var(--t-border);
    letter-spacing: -0.02em;
  }

  .md-live :global(h2) {
    margin: 14px 0 6px 0;
    font-size: 1.08em;
    font-weight: 600;
    color: var(--t-syn-h1);
  }

  .md-live :global(p) {
    margin: 7px 0;
  }

  .md-live :global(blockquote) {
    margin: 10px 0;
    padding: 7px 12px;
    border-left: 3px solid var(--t-accent);
    background: var(--t-accent-soft);
    border-radius: 0 6px 6px 0;
    color: var(--t-secondary);
    font-size: 12.5px;
  }

  .md-live :global(blockquote p) {
    margin: 0;
  }

  .md-live :global(ul) {
    margin: 8px 0;
    padding-left: 0;
    list-style: none;
  }

  .md-live :global(.task-item) {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    margin: 5px 0;
    font-size: 12.5px;
  }

  .md-live :global(.task-box) {
    width: 15px;
    height: 15px;
    margin-top: 2px;
    flex-shrink: 0;
    border-radius: 4px;
    border: 1px solid var(--t-border-strong);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 10px;
    font-weight: 700;
  }

  .md-live :global(.task-box.checked) {
    background: var(--t-accent);
    border-color: var(--t-accent);
    color: var(--t-on-accent);
  }

  .md-live :global(code:not(pre code)) {
    font-family: var(--font-mono);
    font-size: 0.86em;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--t-hover);
    color: var(--t-syn-code);
    border: 1px solid var(--t-border);
  }

  .md-live :global(.math-block) {
    margin: 11px 0;
    padding: 10px 12px;
    border-radius: 8px;
    background: var(--t-panel);
    border: 1px solid var(--t-border);
    overflow-x: auto;
    text-align: center;
  }

  .md-live :global(.code-card) {
    margin: 11px 0;
    border-radius: 8px;
    border: 1px solid var(--t-border);
    background: var(--t-code);
    overflow: hidden;
  }

  .md-live :global(.code-card-head) {
    display: flex;
    justify-content: space-between;
    padding: 4px 10px;
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--t-muted);
    background: var(--t-code-header);
    border-bottom: 1px solid var(--t-border);
  }

  .md-live :global(.code-card pre) {
    margin: 0;
    padding: 10px 12px;
    overflow-x: auto;
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.55;
  }

  .md-live :global(.tk-kw) { color: var(--t-syn-kw); }
  .md-live :global(.tk-type) { color: var(--t-syn-type); }
  .md-live :global(.tk-str) { color: var(--t-syn-str); }
  .md-live :global(.tk-num) { color: var(--t-syn-num); }
  .md-live :global(.tk-fn) { color: var(--t-syn-fn); }
  .md-live :global(.tk-comment) { color: var(--t-syn-comment); font-style: italic; }

  .md-live :global(table) {
    width: 100%;
    border-collapse: collapse;
    margin: 11px 0;
    font-size: 11.5px;
    border: 1px solid var(--t-border);
  }

  .md-live :global(th),
  .md-live :global(td) {
    padding: 6px 9px;
    border-bottom: 1px solid var(--t-border);
    text-align: left;
  }

  .md-live :global(th) {
    background: var(--t-panel);
    color: var(--t-heading);
    font-weight: 600;
  }

  /* Diff tab */
  .diff-workspace {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: auto;
  }

  .diff-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 14px;
    background: var(--t-panel);
    border-bottom: 1px solid var(--t-border);
    gap: 10px;
    flex-wrap: wrap;
  }

  .diff-meta {
    display: flex;
    align-items: center;
    gap: 10px;
    font-family: var(--font-mono);
    font-size: 11.5px;
  }

  .diff-badge {
    padding: 2px 7px;
    border-radius: 4px;
    background: var(--t-accent-soft);
    color: var(--t-accent);
    font-size: 10.5px;
  }

  .diff-file {
    color: var(--t-heading);
    font-weight: 500;
  }

  .diff-stats {
    display: flex;
    gap: 6px;
    font-weight: 600;
  }
  .diff-stats .add { color: var(--t-success); }
  .diff-stats .del { color: var(--t-danger); }

  .pr-chip {
    font-size: 11px;
    font-weight: 500;
    padding: 2px 8px;
    border-radius: 5px;
    background: var(--t-success-soft);
    color: var(--t-success);
  }

  .diff-grid {
    flex: 1;
    display: grid;
    grid-template-columns: 1fr 1fr;
    min-height: 0;
  }

  .diff-col {
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--t-border);
    overflow-x: auto;
  }

  .diff-col:last-child {
    border-right: none;
  }

  .diff-col-head {
    padding: 6px 12px;
    font-size: 11px;
    color: var(--t-muted);
    background: var(--t-sidebar);
    border-bottom: 1px solid var(--t-border);
  }

  .diff-lines {
    padding: 8px 0;
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.7;
  }

  .dline {
    display: flex;
    gap: 10px;
    padding: 1px 12px;
    white-space: pre;
  }

  .dline .ln {
    width: 22px;
    text-align: right;
    color: var(--t-muted);
    opacity: 0.65;
    user-select: none;
  }

  .dline.del {
    background: var(--t-danger-soft);
    color: var(--t-danger);
  }

  .dline.add {
    background: var(--t-success-soft);
    color: var(--t-success);
  }

  .inline-thread {
    margin: 10px 14px 14px 14px;
    padding: 11px 13px;
    border-radius: 8px;
    background: var(--t-panel);
    border: 1px solid var(--t-accent-border);
    transition: opacity 0.2s ease, border-color 0.2s ease;
  }

  .inline-thread.resolved {
    opacity: 0.65;
    border-color: var(--t-border);
  }

  .thread-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 7px;
  }

  .reviewer {
    display: flex;
    align-items: center;
    gap: 7px;
    font-size: 12px;
    color: var(--t-heading);
    flex-wrap: wrap;
  }

  .avatar {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--t-accent);
    color: var(--t-on-accent);
    font-size: 9.5px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .thread-meta {
    color: var(--t-muted);
    font-size: 11px;
  }

  .resolve-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 3px 8px;
    border-radius: 5px;
    border: 1px solid var(--t-border-strong);
    background: var(--t-elevated);
    color: var(--t-text);
    font-size: 11px;
    cursor: pointer;
  }

  .resolve-btn:hover {
    border-color: var(--t-accent);
    color: var(--t-accent);
  }

  .thread-body {
    margin: 0;
    font-size: 12px;
    color: var(--t-secondary);
    line-height: 1.55;
  }

  .thread-body code {
    font-family: var(--font-mono);
    color: var(--t-syn-code);
  }

  /* Notes tab */
  .notes-workspace {
    flex: 1;
    display: grid;
    grid-template-columns: 1.45fr 0.85fr;
    min-height: 0;
    overflow: hidden;
  }

  .notes-col {
    display: flex;
    flex-direction: column;
    min-height: 0;
    border-right: 1px solid var(--t-border);
    padding: 12px 14px;
    gap: 10px;
  }

  .notes-toolbar {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .search-box {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 10px;
    height: 34px;
    border-radius: 7px;
    background: var(--t-input);
    border: 1px solid var(--t-border-strong);
    color: var(--t-muted);
  }

  .search-box input {
    flex: 1;
    border: none;
    outline: none;
    background: transparent;
    color: var(--t-heading);
    font-size: 12px;
  }

  .tag-pills {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;
  }

  .tag-pill {
    padding: 2px 9px;
    border-radius: 5px;
    border: 1px solid var(--t-border);
    background: transparent;
    color: var(--t-secondary);
    font-size: 11px;
    cursor: pointer;
  }

  .tag-pill.active {
    background: var(--t-accent-soft);
    border-color: var(--t-accent-border);
    color: var(--t-accent);
  }

  .notes-grid {
    flex: 1;
    overflow: auto;
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    align-content: start;
  }

  .note-card {
    padding: 10px;
    border-radius: 8px;
    background: var(--t-panel);
    border: 1px solid var(--t-border);
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .note-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 6px;
  }

  .note-title-row {
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    font-weight: 600;
    color: var(--t-heading);
  }

  .pin-icon {
    color: var(--t-accent);
  }

  .bm25 {
    font-family: var(--font-mono);
    font-size: 9.5px;
    color: var(--t-success);
    background: var(--t-success-soft);
    padding: 1px 5px;
    border-radius: 4px;
    white-space: nowrap;
  }

  .note-code {
    margin: 0;
    padding: 7px 9px;
    border-radius: 6px;
    background: var(--t-code);
    border: 1px solid var(--t-border);
    font-family: var(--font-mono);
    font-size: 10.5px;
    line-height: 1.5;
    color: var(--t-syn-code);
    overflow-x: auto;
  }

  .note-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .note-tags {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
  }

  .lang-chip {
    font-family: var(--font-mono);
    font-size: 9.5px;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--t-accent-soft);
    color: var(--t-accent);
  }

  .mini-tag {
    font-size: 10px;
    color: var(--t-muted);
    padding: 1px 4px;
  }

  .copy-mini {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 7px;
    border-radius: 5px;
    border: 1px solid var(--t-border);
    background: var(--t-elevated);
    color: var(--t-secondary);
    font-size: 10.5px;
    cursor: pointer;
  }

  .copy-mini:hover {
    color: var(--t-heading);
    border-color: var(--t-accent);
  }

  .snippets-side {
    background: var(--t-preview);
    padding: 12px;
    display: flex;
    flex-direction: column;
    gap: 9px;
    overflow: auto;
  }

  .snippets-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--t-heading);
  }

  .snip-card {
    padding: 10px;
    border-radius: 8px;
    background: var(--t-panel);
    border: 1px solid var(--t-border);
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .snip-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .snip-trigger {
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 600;
    color: var(--t-accent);
  }

  .snip-scope {
    font-size: 10px;
    color: var(--t-muted);
  }

  .snip-name {
    font-size: 12px;
    color: var(--t-heading);
  }

  .snip-stops {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-top: 2px;
  }

  .stop-chip {
    font-family: var(--font-mono);
    font-size: 9.5px;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--t-code);
    border: 1px dashed var(--t-accent-border);
    color: var(--t-syn-kw);
  }

  /* Status bar */
  .statusbar {
    height: 29px;
    padding: 0 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    background: var(--t-rail);
    border-top: 1px solid var(--t-border);
    font-size: 11px;
    user-select: none;
  }

  .sb-left,
  .sb-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .sb-item.strong {
    font-weight: 600;
    color: var(--t-heading);
  }

  .sb-pill {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 1px 7px;
    border-radius: 4px;
    background: var(--t-hover);
    color: var(--t-secondary);
    font-size: 10.5px;
  }

  .sb-pill.accent {
    background: var(--t-accent-soft);
    color: var(--t-accent);
  }

  .sb-pill.success {
    background: var(--t-success-soft);
    color: var(--t-success);
  }

  .sb-muted {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--t-muted);
  }

  @media (max-width: 980px) {
    .mini-sidebar {
      display: none;
    }
    .notes-workspace {
      grid-template-columns: 1fr;
    }
    .snippets-side {
      display: none;
    }
  }

  @media (max-width: 760px) {
    .shell-body {
      height: 540px;
    }
    .activity-rail {
      width: 38px;
    }
    .split-workspace {
      flex-direction: column;
    }
    .editor-half {
      flex: 0 0 46% !important;
      border-bottom: 1px solid var(--t-border);
    }
    .split-handle,
    .theme-switcher,
    .workspace-crumb,
    .hide-sm {
      display: none;
    }
    .diff-grid,
    .notes-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
