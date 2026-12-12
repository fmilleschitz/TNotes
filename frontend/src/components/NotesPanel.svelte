<script lang="ts">
  import { onDestroy } from 'svelte';
  import type { CodeNote, TagCount } from '../lib/types';

  interface Props {
    notes: CodeNote[];
    tags: TagCount[];
    hasActiveTab: boolean;
    onSearch: (query: string, tag: string, language: string) => Promise<void>;
    onSaveNote: (note: CodeNote) => Promise<void>;
    onDeleteNote: (id: string) => Promise<void>;
    onTogglePin: (id: string) => Promise<void>;
    onInsertNote: (note: CodeNote) => void;
    onCopyNote: (note: CodeNote) => void;
  }

  let {
    notes,
    tags,
    hasActiveTab,
    onSearch,
    onSaveNote,
    onDeleteNote,
    onTogglePin,
    onInsertNote,
    onCopyNote,
  }: Props = $props();

  let query = $state('');
  let selectedTag = $state('');
  let selectedLang = $state('all');

  let editing = $state(false);
  let formId = $state('');
  let formTitle = $state('');
  let formLanguage = $state('go');
  let formDescription = $state('');
  let formTags = $state('');
  let formCode = $state('');
  let formPinned = $state(false);
  let saving = $state(false);
  let formError = $state('');

  let debounceTimer: ReturnType<typeof setTimeout> | null = null;

  function triggerSearch(immediate = false) {
    if (debounceTimer) clearTimeout(debounceTimer);
    if (immediate) {
      void onSearch(query, selectedTag, selectedLang);
      return;
    }
    debounceTimer = setTimeout(() => {
      void onSearch(query, selectedTag, selectedLang);
    }, 80);
  }

  function toggleTag(tag: string) {
    selectedTag = selectedTag === tag ? '' : tag;
    triggerSearch(true);
  }

  function startNew() {
    editing = true;
    formId = '';
    formTitle = '';
    formLanguage = 'go';
    formDescription = '';
    formTags = selectedTag || '';
    formCode = '';
    formPinned = false;
    formError = '';
  }

  function startEdit(note: CodeNote) {
    editing = true;
    formId = note.id;
    formTitle = note.title;
    formLanguage = note.language || 'text';
    formDescription = note.description;
    formTags = (note.tags ?? []).join(', ');
    formCode = note.code;
    formPinned = note.pinned;
    formError = '';
  }

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    formError = '';
    if (!formTitle.trim()) {
      formError = 'Title is required.';
      return;
    }
    saving = true;
    try {
      const parsedTags = formTags
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean);
      await onSaveNote({
        id: formId,
        title: formTitle.trim(),
        language: formLanguage.trim() || 'text',
        description: formDescription.trim(),
        tags: parsedTags,
        code: formCode,
        pinned: formPinned,
        createdAt: 0,
        updatedAt: 0,
      });
      editing = false;
      await onSearch(query, selectedTag, selectedLang);
    } catch (err) {
      formError = err instanceof Error ? err.message : String(err);
    } finally {
      saving = false;
    }
  }

  onDestroy(() => {
    if (debounceTimer) clearTimeout(debounceTimer);
  });
</script>

<aside class="panel">
  <div class="panel-header">
    <div class="panel-title">
      <span class="label">CODE NOTES</span>
      <span class="sub">SQLite FTS5 Search</span>
    </div>
    <button type="button" class="icon-btn accent" onclick={startNew}>+ New</button>
  </div>

  {#if editing}
    <form class="editor-form" onsubmit={handleSubmit}>
      <div class="form-title">{formId ? 'Edit Code Note' : 'New Code Note'}</div>

      {#if formError}
        <div class="form-error">{formError}</div>
      {/if}

      <label class="field">
        <span>Title</span>
        <input bind:value={formTitle} placeholder="e.g. Go Context Timeout Pattern" />
      </label>

      <div class="row-2">
        <label class="field">
          <span>Language</span>
          <input bind:value={formLanguage} placeholder="go, sql, ts, py..." class="mono" />
        </label>
        <label class="field">
          <span>Tags (comma-separated)</span>
          <input bind:value={formTags} placeholder="go, cli, security" />
        </label>
      </div>

      <label class="field">
        <span>Description</span>
        <input bind:value={formDescription} placeholder="When and why to use this pattern" />
      </label>

      <label class="field">
        <span>Code</span>
        <textarea bind:value={formCode} rows="8" class="mono" placeholder="Paste reusable code..."></textarea>
      </label>

      <label class="checkbox-row">
        <input type="checkbox" bind:checked={formPinned} />
        <span>Pin note to top</span>
      </label>

      <div class="form-actions">
        <button type="button" class="btn" onclick={() => (editing = false)}>Cancel</button>
        <button type="submit" class="btn primary" disabled={saving}>
          {saving ? 'Saving...' : 'Save Note'}
        </button>
      </div>
    </form>
  {:else}
    <div class="controls">
      <input
        type="text"
        class="search-input"
        placeholder="Full-text FTS5 search..."
        bind:value={query}
        oninput={() => triggerSearch(false)}
      />

      <div class="filter-row">
        <select
          class="lang-select"
          bind:value={selectedLang}
          onchange={() => triggerSearch(true)}
          aria-label="Filter by language"
        >
          <option value="all">All Languages</option>
          <option value="go">Go</option>
          <option value="typescript">TypeScript</option>
          <option value="javascript">JavaScript</option>
          <option value="python">Python</option>
          <option value="rust">Rust</option>
          <option value="sql">SQL</option>
          <option value="c">C / C++</option>
          <option value="java">Java</option>
          <option value="bash">Bash</option>
          <option value="markdown">Markdown</option>
        </select>

        {#if selectedTag || query || selectedLang !== 'all'}
          <button
            type="button"
            class="clear-btn"
            onclick={() => {
              query = '';
              selectedTag = '';
              selectedLang = 'all';
              triggerSearch(true);
            }}
          >
            Clear
          </button>
        {/if}
      </div>

      {#if tags.length > 0}
        <div class="tag-pills">
          {#each tags as tc (tc.tag)}
            <button
              type="button"
              class="tag-pill"
              class:active={selectedTag === tc.tag}
              onclick={() => toggleTag(tc.tag)}
            >
              #{tc.tag} <span class="cnt">{tc.count}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="list-scroll">
      {#if notes.length === 0}
        <div class="empty">
          No matching code notes. Create one or adjust your search query.
        </div>
      {:else}
        {#each notes as note (note.id)}
          <div class="card" class:pinned={note.pinned}>
            <div class="card-top">
              <div class="card-title" title={note.title}>{note.title}</div>
              <div class="card-meta">
                <span class="lang-badge">{note.language}</span>
                <button
                  type="button"
                  class="pin-btn"
                  class:active={note.pinned}
                  title={note.pinned ? 'Unpin' : 'Pin to top'}
                  onclick={() => void onTogglePin(note.id)}
                >
                  ★
                </button>
              </div>
            </div>

            {#if note.description}
              <div class="card-desc">{note.description}</div>
            {/if}

            {#if note.code}
              <pre class="card-code">{note.code}</pre>
            {/if}

            {#if note.tags.length > 0}
              <div class="card-tags">
                {#each note.tags as t (t)}
                  <button type="button" class="mini-tag" onclick={() => toggleTag(t)}>#{t}</button>
                {/each}
              </div>
            {/if}

            <div class="card-actions">
              <button
                type="button"
                class="mini-btn primary"
                disabled={!hasActiveTab}
                title={hasActiveTab ? 'Insert fenced code block into editor' : 'Open a document first'}
                onclick={() => onInsertNote(note)}
              >
                Insert
              </button>
              <button type="button" class="mini-btn" onclick={() => onCopyNote(note)}>Copy</button>
              <button type="button" class="mini-btn" onclick={() => startEdit(note)}>Edit</button>
              <button
                type="button"
                class="mini-btn danger"
                onclick={async () => {
                  if (!window.confirm(`Delete code note "${note.title}"?`)) return;
                  await onDeleteNote(note.id);
                  await onSearch(query, selectedTag, selectedLang);
                }}
              >
                Delete
              </button>
            </div>
          </div>
        {/each}
      {/if}
    </div>
  {/if}
</aside>

<style>
  .panel {
    height: 100%;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
  }

  .panel-header {
    height: var(--topbar-height);
    padding: 0 10px 0 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-subtle);
    gap: 8px;
    flex-shrink: 0;
  }

  .panel-title {
    display: flex;
    flex-direction: column;
    line-height: 1.15;
  }

  .panel-title .label {
    font-size: 9.5px;
    letter-spacing: 0.08em;
    color: var(--text-muted);
    font-weight: 600;
  }

  .panel-title .sub {
    font-size: 11.5px;
    color: var(--text-primary);
    font-weight: 600;
  }

  .icon-btn.accent {
    background: var(--accent-soft);
    border: 1px solid rgba(56, 189, 248, 0.35);
    color: var(--accent);
    border-radius: 4px;
    padding: 3px 8px;
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
  }

  .controls {
    padding: 8px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .search-input {
    width: 100%;
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 5px;
    padding: 5px 8px;
    font-size: 12px;
    outline: none;
  }

  .search-input:focus {
    border-color: var(--accent);
  }

  .filter-row {
    display: flex;
    gap: 5px;
  }

  .lang-select {
    flex: 1;
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 4px;
    padding: 4px 6px;
    font-size: 11.5px;
    color: var(--text-secondary);
    outline: none;
  }

  .clear-btn {
    background: transparent;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    padding: 2px 7px;
    font-size: 11px;
    color: var(--text-muted);
    cursor: pointer;
  }

  .clear-btn:hover {
    color: var(--text-primary);
  }

  .tag-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    max-height: 58px;
    overflow-y: auto;
  }

  .tag-pill {
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 999px;
    padding: 2px 7px;
    font-size: 10.5px;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .tag-pill.active {
    background: var(--accent-soft);
    border-color: rgba(56, 189, 248, 0.45);
    color: var(--accent);
  }

  .tag-pill .cnt {
    color: var(--text-muted);
    font-size: 9.5px;
  }

  .list-scroll {
    flex: 1;
    overflow-y: auto;
    padding: 8px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .empty {
    padding: 24px 12px;
    text-align: center;
    color: var(--text-muted);
    font-size: 12px;
    line-height: 1.5;
  }

  .card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
    padding: 9px 10px;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .card.pinned {
    border-color: rgba(251, 191, 36, 0.35);
  }

  .card-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .card-title {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .card-meta {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  .lang-badge {
    font-family: var(--font-mono);
    font-size: 10px;
    padding: 1px 5px;
    border-radius: 3px;
    background: var(--bg-app);
    color: var(--accent);
    border: 1px solid var(--border-subtle);
  }

  .pin-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    font-size: 13px;
    padding: 0 2px;
    line-height: 1;
  }

  .pin-btn.active {
    color: var(--dirty);
  }

  .card-desc {
    font-size: 11.5px;
    color: var(--text-muted);
    line-height: 1.35;
  }

  .card-code {
    margin: 2px 0 0 0;
    padding: 6px 8px;
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 11px;
    line-height: 1.4;
    color: var(--text-secondary);
    max-height: 92px;
    overflow: hidden;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .card-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .mini-tag {
    background: transparent;
    border: none;
    padding: 0;
    font-size: 10.5px;
    color: var(--text-muted);
    cursor: pointer;
  }

  .mini-tag:hover {
    color: var(--accent);
  }

  .card-actions {
    display: flex;
    gap: 4px;
    margin-top: 2px;
  }

  .mini-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    padding: 3px 7px;
    font-size: 11px;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .mini-btn:hover:not(:disabled) {
    color: var(--text-primary);
    border-color: var(--accent);
  }

  .mini-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .mini-btn.primary {
    background: var(--accent-soft);
    border-color: rgba(56, 189, 248, 0.4);
    color: var(--accent);
    font-weight: 600;
  }

  .mini-btn.danger:hover {
    border-color: var(--danger);
    color: var(--danger);
  }

  .editor-form {
    flex: 1;
    overflow-y: auto;
    padding: 10px;
    display: flex;
    flex-direction: column;
    gap: 9px;
  }

  .form-title {
    font-size: 13px;
    font-weight: 650;
    color: var(--text-primary);
  }

  .form-error {
    padding: 6px 8px;
    border-radius: 4px;
    background: rgba(248, 113, 113, 0.14);
    border: 1px solid rgba(248, 113, 113, 0.4);
    color: var(--danger);
    font-size: 11.5px;
  }

  .row-2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11px;
    color: var(--text-muted);
  }

  .field input,
  .field textarea {
    width: 100%;
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    padding: 5px 7px;
    font-size: 12px;
    color: var(--text-primary);
    outline: none;
  }

  .field textarea {
    resize: vertical;
    line-height: 1.45;
  }

  .field input:focus,
  .field textarea:focus {
    border-color: var(--accent);
  }

  .mono {
    font-family: var(--font-mono);
  }

  .checkbox-row {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;
    margin-top: 4px;
  }

  .btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    padding: 5px 11px;
    font-size: 12px;
    cursor: pointer;
  }

  .btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: #082f49;
    font-weight: 600;
  }
</style>
