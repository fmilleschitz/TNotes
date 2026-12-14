<script lang="ts">
  import type { Snippet } from '../lib/types';

  interface Props {
    snippets: Snippet[];
    hasWorkspace: boolean;
    hasActiveTab: boolean;
    onInsertSnippet: (snippet: Snippet) => void;
    onSaveSnippet: (snippet: Snippet) => Promise<void>;
    onDeleteSnippet: (id: string) => Promise<void>;
    onRefresh: () => Promise<void>;
  }

  let {
    snippets,
    hasWorkspace,
    hasActiveTab,
    onInsertSnippet,
    onSaveSnippet,
    onDeleteSnippet,
    onRefresh,
  }: Props = $props();

  let search = $state('');
  let scopeFilter = $state<'all' | 'workspace' | 'user'>('all');

  let editing = $state(false);
  let formId = $state('');
  let formFilePath = $state('');
  let formTitle = $state('');
  let formTrigger = $state('!');
  let formLanguage = $state('markdown');
  let formScope = $state<'user' | 'workspace'>('user');
  let formFormat = $state<'yaml' | 'md'>('yaml');
  let formDescription = $state('');
  let formTags = $state('');
  let formBody = $state('');
  let saving = $state(false);
  let formError = $state('');

  let filteredSnippets = $derived.by(() => {
    const q = search.trim().toLowerCase();
    return snippets.filter((s) => {
      if (scopeFilter !== 'all' && s.scope !== scopeFilter) return false;
      if (!q) return true;
      return (
        s.trigger.toLowerCase().includes(q) ||
        s.title.toLowerCase().includes(q) ||
        (s.language || '').toLowerCase().includes(q) ||
        (s.description || '').toLowerCase().includes(q) ||
        (s.tags ?? []).some((t) => t.toLowerCase().includes(q))
      );
    });
  });

  function startNew() {
    editing = true;
    formId = '';
    formFilePath = '';
    formTitle = '';
    formTrigger = '!';
    formLanguage = 'markdown';
    formScope = hasWorkspace ? 'workspace' : 'user';
    formFormat = 'yaml';
    formDescription = '';
    formTags = '';
    formBody = '';
    formError = '';
  }

  function startEdit(s: Snippet) {
    editing = true;
    formId = s.id;
    formFilePath = s.filePath ?? '';
    formTitle = s.title;
    formTrigger = s.trigger;
    formLanguage = s.language || 'any';
    formScope = s.scope === 'workspace' ? 'workspace' : 'user';
    formFormat = s.format === 'md' ? 'md' : 'yaml';
    formDescription = s.description ?? '';
    formTags = (s.tags ?? []).join(', ');
    formBody = s.body;
    formError = '';
  }

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    formError = '';
    if (!formTitle.trim() || !formTrigger.trim() || !formBody.trim()) {
      formError = 'Title, trigger, and body are required.';
      return;
    }
    saving = true;
    try {
      const tags = formTags
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean);
      await onSaveSnippet({
        id: formId,
        filePath: formFilePath,
        title: formTitle.trim(),
        trigger: formTrigger.trim(),
        language: formLanguage.trim() || 'any',
        scope: formScope,
        format: formFormat,
        description: formDescription.trim(),
        tags,
        body: formBody,
      });
      editing = false;
    } catch (err) {
      formError = err instanceof Error ? err.message : String(err);
    } finally {
      saving = false;
    }
  }
</script>

<aside class="panel">
  <div class="panel-header">
    <div class="panel-title">
      <span class="label">SNIPPETS</span>
      <span class="sub">YAML / MD · Tab-Stops</span>
    </div>
    <div class="header-actions">
      <button type="button" class="icon-btn" title="Refresh snippets" onclick={() => void onRefresh()}>
        ↻
      </button>
      <button type="button" class="icon-btn accent" title="New snippet" onclick={startNew}>
        + New
      </button>
    </div>
  </div>

  {#if editing}
    <form class="editor-form" onsubmit={handleSubmit}>
      <div class="form-title">{formId ? 'Edit Snippet' : 'New Snippet'}</div>

      {#if formError}
        <div class="form-error">{formError}</div>
      {/if}

      <label class="field">
        <span>Title</span>
        <input bind:value={formTitle} placeholder="e.g. Go HTTP Handler" />
      </label>

      <div class="row-2">
        <label class="field">
          <span>Trigger</span>
          <input bind:value={formTrigger} placeholder="!http" class="mono" />
        </label>
        <label class="field">
          <span>Language</span>
          <input bind:value={formLanguage} placeholder="go, markdown, any" class="mono" />
        </label>
      </div>

      <div class="row-2">
        <label class="field">
          <span>Scope</span>
          <select bind:value={formScope}>
            <option value="user">User (Global)</option>
            <option value="workspace" disabled={!hasWorkspace}>Workspace (.doceditor)</option>
          </select>
        </label>
        <label class="field">
          <span>File Format</span>
          <select bind:value={formFormat}>
            <option value="yaml">.yaml</option>
            <option value="md">.md (frontmatter)</option>
          </select>
        </label>
      </div>

      <label class="field">
        <span>Description</span>
        <input bind:value={formDescription} placeholder="Short summary shown in autocomplete" />
      </label>

      <label class="field">
        <span>Tags (comma-separated)</span>
        <input bind:value={formTags} placeholder="go, http, api" />
      </label>

      <label class="field">
        <span>Body <small>($1, {'${2:default}'}, $0)</small></span>
        <textarea bind:value={formBody} rows="7" class="mono" placeholder={'func ${1:name}() {\n\t$0\n}'}></textarea>
      </label>

      <div class="form-actions">
        <button type="button" class="btn" onclick={() => (editing = false)}>Cancel</button>
        <button type="submit" class="btn primary" disabled={saving}>
          {saving ? 'Saving...' : 'Save Snippet'}
        </button>
      </div>
    </form>
  {:else}
    <div class="controls">
      <input
        type="text"
        class="search-input"
        placeholder="Filter triggers, titles, tags..."
        bind:value={search}
      />
      <div class="scope-tabs">
        <button type="button" class:active={scopeFilter === 'all'} onclick={() => (scopeFilter = 'all')}>
          All ({snippets.length})
        </button>
        <button
          type="button"
          class:active={scopeFilter === 'workspace'}
          onclick={() => (scopeFilter = 'workspace')}
        >
          Team
        </button>
        <button type="button" class:active={scopeFilter === 'user'} onclick={() => (scopeFilter = 'user')}>
          User
        </button>
      </div>
    </div>

    <div class="tip-bar">
      Type trigger (e.g. <code>!http</code>, <code>!table</code>) in editor, then press <kbd>Tab</kbd> to jump stops.
    </div>

    <div class="list-scroll">
      {#if filteredSnippets.length === 0}
        <div class="empty">No snippets match your filter.</div>
      {:else}
        {#each filteredSnippets as item (`${item.scope}:${item.language}:${item.trigger}:${item.id}`)}
          <div class="card">
            <div class="card-top">
              <span class="trigger">{item.trigger}</span>
              <span class="badges">
                <span class="badge lang">{item.language || 'any'}</span>
                <span class="badge fmt">{(item.format || 'yaml').toUpperCase()}</span>
                <span class="badge scope" class:team={item.scope === 'workspace'}>
                  {item.scope === 'workspace' ? 'Team' : 'User'}
                </span>
              </span>
            </div>
            <div class="card-title">{item.title}</div>
            {#if item.description}
              <div class="card-desc">{item.description}</div>
            {/if}
            <pre class="card-preview">{item.body}</pre>
            <div class="card-actions">
              <button
                type="button"
                class="mini-btn primary"
                disabled={!hasActiveTab}
                title={hasActiveTab ? 'Expand snippet at cursor with Tab-stops' : 'Open a document first'}
                onclick={() => onInsertSnippet(item)}
              >
                Insert
              </button>
              <button type="button" class="mini-btn" onclick={() => startEdit(item)}>Edit</button>
              <button
                type="button"
                class="mini-btn danger"
                onclick={() => {
                  if (window.confirm(`Delete snippet "${item.title}" (${item.trigger})?`)) {
                    void onDeleteSnippet(item.id);
                  }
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
    min-width: 0;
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

  .header-actions {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .icon-btn {
    background: transparent;
    border: 1px solid var(--border-subtle);
    color: var(--text-secondary);
    border-radius: 4px;
    padding: 3px 7px;
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
  }

  .icon-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .icon-btn.accent {
    background: var(--accent-soft);
    border-color: var(--accent-border);
    color: var(--accent);
  }

  .controls {
    padding: 10px;
    display: flex;
    flex-direction: column;
    gap: 7px;
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .search-input {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
    padding: 6px 9px;
    font-size: 12px;
  }

  .search-input:focus {
    border-color: var(--accent);
  }

  .scope-tabs {
    display: flex;
    gap: 4px;
  }

  .scope-tabs button {
    flex: 1;
    background: var(--bg-input);
    border: 1px solid var(--border-subtle);
    border-radius: 6px;
    padding: 4px 6px;
    font-size: 11px;
    color: var(--text-muted);
    cursor: pointer;
  }

  .scope-tabs button.active {
    background: var(--accent-soft);
    border-color: var(--accent-border);
    color: var(--accent);
    font-weight: 600;
  }

  .tip-bar {
    padding: 7px 10px;
    font-size: 11px;
    color: var(--text-muted);
    background: var(--accent-soft);
    border-bottom: 1px solid var(--border-subtle);
    line-height: 1.4;
  }

  .tip-bar code,
  .tip-bar kbd {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--accent);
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
  }

  .card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 9px;
    padding: 10px 11px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    box-shadow: var(--shadow-card);
  }

  .card-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .trigger {
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 700;
    color: var(--accent);
    background: var(--accent-soft);
    padding: 1px 6px;
    border-radius: 4px;
  }

  .badges {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
  }

  .badge {
    font-family: var(--font-mono);
    font-size: 9.5px;
    padding: 1px 5px;
    border-radius: 3px;
    background: var(--bg-app);
    color: var(--text-muted);
    border: 1px solid var(--border-subtle);
  }

  .badge.team {
    color: var(--success);
    border-color: var(--success);
    background: var(--success-soft);
  }

  .card-title {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .card-desc {
    font-size: 11.5px;
    color: var(--text-muted);
    line-height: 1.35;
  }

  .card-preview {
    margin: 2px 0 0 0;
    padding: 7px 9px;
    background: var(--bg-code);
    border: 1px solid var(--border-subtle);
    border-radius: 6px;
    font-family: var(--font-editor, var(--font-mono));
    font-size: 11px;
    line-height: 1.45;
    color: var(--text-secondary);
    max-height: 76px;
    overflow: hidden;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .card-actions {
    display: flex;
    gap: 5px;
    margin-top: 3px;
  }

  .mini-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    padding: 3px 8px;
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
    border-color: var(--accent-border);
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
    padding: 12px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .form-title {
    font-size: 13px;
    font-weight: 650;
    color: var(--text-heading);
  }

  .form-error {
    padding: 7px 9px;
    border-radius: 6px;
    background: var(--danger-soft);
    border: 1px solid var(--danger);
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
  .field select,
  .field textarea {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 6px 8px;
    font-size: 12px;
    color: var(--text-primary);
  }

  .field textarea {
    resize: vertical;
    line-height: 1.45;
  }

  .field input:focus,
  .field select:focus,
  .field textarea:focus {
    border-color: var(--accent);
  }

  .mono {
    font-family: var(--font-mono);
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
    color: var(--text-on-accent);
    font-weight: 600;
  }
</style>
