<script lang="ts">
  import { getFontPreset, getThemePreset, type AppearanceSettings } from '../lib/appearance';
  import type { CursorMetrics, GitRepoSummary, LicenseStatus, OpenTab, PullRequest } from '../lib/types';
  import Icon from './Icon.svelte';

  const EXT_LABELS: Record<string, string> = {
    md: 'Markdown', markdown: 'Markdown', mdown: 'Markdown', mkd: 'Markdown', mdx: 'Markdown',
    go: 'Go', js: 'JavaScript', jsx: 'JavaScript', mjs: 'JavaScript', cjs: 'JavaScript',
    ts: 'TypeScript', tsx: 'TypeScript', mts: 'TypeScript', py: 'Python', rs: 'Rust',
    java: 'Java', c: 'C/C++', h: 'C/C++', cpp: 'C/C++', cc: 'C/C++', cxx: 'C/C++', hpp: 'C/C++',
    sql: 'SQL', json: 'JSON', jsonc: 'JSON', html: 'HTML', htm: 'HTML', xml: 'HTML', svg: 'HTML',
    svelte: 'HTML', css: 'CSS', scss: 'CSS', yaml: 'YAML', yml: 'YAML',
  };

  function languageLabelForFile(filePath: string): string {
    const dot = filePath.lastIndexOf('.');
    const ext = dot >= 0 ? filePath.slice(dot + 1).toLowerCase() : '';
    if (!ext) return 'Markdown';
    return EXT_LABELS[ext] ?? ext.toUpperCase();
  }

  interface Props {
    workspaceName: string;
    gitSummary: GitRepoSummary;
    activePR: PullRequest | null;
    activeFileCommentCount: number;
    licenseStatus: LicenseStatus;
    appearance: AppearanceSettings;
    appVersion: string;
    activeTab: OpenTab | null;
    cursor: CursorMetrics;
    scrollSyncEnabled: boolean;
    showPreview: boolean;
    statusMessage: string;
    onOpenGit: () => void;
    onOpenSettings: (tab: 'appearance' | 'license' | 'updates') => void;
    onToggleScrollSync: () => void;
    onTogglePreview: () => void;
    onOpenExport: () => void;
    onOpenCommands: () => void;
  }

  let {
    workspaceName,
    gitSummary,
    activePR,
    activeFileCommentCount,
    licenseStatus,
    appearance,
    appVersion,
    activeTab,
    cursor,
    scrollSyncEnabled,
    showPreview,
    statusMessage,
    onOpenGit,
    onOpenSettings,
    onToggleScrollSync,
    onTogglePreview,
    onOpenExport,
    onOpenCommands,
  }: Props = $props();

  let languageLabel = $derived(activeTab ? languageLabelForFile(activeTab.path) : 'Plain Text');
  let themeName = $derived(getThemePreset(appearance.themeId).name);
  let editorFontName = $derived(getFontPreset(appearance.editorFont).name);
</script>

<footer class="statusbar">
  <div class="left">
    <span class="workspace">{workspaceName || 'No Workspace'}</span>
    {#if gitSummary.isRepo}
      <button
        type="button"
        class="status-pill mono"
        onclick={onOpenGit}
        title="Open Git & Team Panel (Ctrl+Shift+G)"
      >
        <Icon name="git-branch" size={12} />
        <span>{gitSummary.branch || 'detached'}</span>
        {#if gitSummary.ahead > 0}<span class="delta">↑{gitSummary.ahead}</span>{/if}
        {#if gitSummary.behind > 0}<span class="delta">↓{gitSummary.behind}</span>{/if}
      </button>
    {/if}
    {#if activePR}
      <button
        type="button"
        class="status-pill accent mono"
        onclick={onOpenGit}
        title={`Active review: #${activePR.number} ${activePR.title}`}
      >
        <span>PR #{activePR.number}</span>
        {#if activeFileCommentCount > 0}
          <span class="pr-comments"><Icon name="message" size={11} /> {activeFileCommentCount}</span>
        {/if}
      </button>
    {/if}
    {#if activeTab}
      <span class="filepath" title={activeTab.path}>{activeTab.path}</span>
      {#if activeTab.dirty}
        <span class="state-dot dirty" title="Unsaved changes">● Unsaved</span>
      {:else if activeTab.externallyModified}
        <span class="state-dot external">● Changed on disk</span>
      {/if}
    {/if}
    {#if statusMessage}
      <span class="toast">{statusMessage}</span>
    {/if}
  </div>

  <div class="right">
    {#if activeTab}
      <span class="metric">Ln {cursor.line}, Col {cursor.col}</span>
      <span class="sep">·</span>
      <span class="metric">{cursor.wordCount} words</span>
      <span class="sep">·</span>
      <span class="metric">{languageLabel}</span>
    {/if}

    <button
      type="button"
      class="status-btn"
      onclick={() => onOpenSettings('appearance')}
      title={`Theme: ${themeName} · Font: ${editorFontName} (${appearance.editorFontSize}px) — click to customize (Ctrl+,)`}
    >
      <Icon name="palette" size={12} />
      <span>{themeName}</span>
      <span class="font-chip">{appearance.editorFontSize}px</span>
    </button>

    <button
      type="button"
      class="status-btn"
      class:active={scrollSyncEnabled}
      onclick={onToggleScrollSync}
      title="Toggle synchronized editor/preview scrolling"
    >
      <Icon name="link" size={12} />
      <span>Sync</span>
    </button>

    <button
      type="button"
      class="status-btn"
      class:active={showPreview}
      onclick={onTogglePreview}
      title="Toggle live preview pane (Ctrl+\)"
    >
      <Icon name={showPreview ? 'eye' : 'eye-off'} size={12} />
      <span>Preview</span>
    </button>

    {#if activeTab}
      <button
        type="button"
        class="status-btn"
        onclick={onOpenExport}
        title="Export active document as HTML or PDF (Ctrl+E)"
      >
        <Icon name="export" size={12} />
        <span>Export</span>
      </button>
    {/if}

    <button
      type="button"
      class="status-btn"
      class:active={licenseStatus.valid}
      onclick={() => onOpenSettings('license')}
      title="Enterprise License & Auto-Updater"
    >
      <Icon name="shield" size={12} />
      <span>{licenseStatus.valid ? licenseStatus.license?.organization || 'Enterprise' : `v${appVersion}`}</span>
    </button>

    <button
      type="button"
      class="status-btn"
      onclick={onOpenCommands}
      title="Open Command Palette (Ctrl+Shift+P)"
    >
      <Icon name="command" size={12} />
    </button>
  </div>
</footer>

<style>
  .statusbar {
    height: var(--statusbar-height);
    background: var(--bg-sidebar);
    border-top: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px;
    font-size: 11.5px;
    color: var(--text-secondary);
    user-select: none;
    gap: 12px;
    flex-shrink: 0;
  }

  .left,
  .right {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .workspace {
    color: var(--text-heading);
    font-weight: 600;
    margin-right: 2px;
  }

  .filepath {
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 300px;
    font-size: 11px;
  }

  .state-dot {
    font-size: 11px;
    font-weight: 550;
  }

  .state-dot.dirty {
    color: var(--dirty);
  }

  .state-dot.external {
    color: var(--warning);
  }

  .toast {
    color: var(--accent);
    margin-left: 6px;
    font-weight: 500;
  }

  .metric {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text-muted);
  }

  .sep {
    color: var(--border-strong);
  }

  .status-pill,
  .status-btn {
    background: transparent;
    border: 1px solid transparent;
    border-radius: 5px;
    padding: 2px 7px;
    font-size: 11px;
    cursor: pointer;
    color: var(--text-muted);
    display: inline-flex;
    align-items: center;
    gap: 4px;
    transition: background 110ms ease, color 110ms ease;
    white-space: nowrap;
  }

  .status-pill {
    color: var(--text-secondary);
  }

  .status-pill:hover,
  .status-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .status-btn.active,
  .status-pill.accent {
    color: var(--accent);
    background: var(--accent-soft);
  }

  .font-chip {
    font-family: var(--font-mono);
    font-size: 10px;
    opacity: 0.78;
  }

  .delta {
    color: var(--accent);
  }

  .pr-comments {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  .mono {
    font-family: var(--font-mono);
  }
</style>
