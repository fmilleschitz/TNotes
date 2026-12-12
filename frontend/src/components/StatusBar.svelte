<script lang="ts">
  import type { CursorMetrics, GitRepoSummary, LicenseStatus, OpenTab, PullRequest } from '../lib/types';
  import { languageLabelForFile } from '../editor/cmSetup';

  interface Props {
    workspaceName: string;
    gitSummary: GitRepoSummary;
    activePR: PullRequest | null;
    activeFileCommentCount: number;
    licenseStatus: LicenseStatus;
    appVersion: string;
    activeTab: OpenTab | null;
    cursor: CursorMetrics;
    scrollSyncEnabled: boolean;
    showPreview: boolean;
    statusMessage: string;
    onOpenGit: () => void;
    onOpenSettings: (tab: 'license' | 'updates') => void;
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
</script>

<footer class="statusbar">
  <div class="left">
    <span class="badge workspace">{workspaceName || 'No Workspace'}</span>
    {#if gitSummary.isRepo}
      <button
        type="button"
        class="branch-btn"
        onclick={onOpenGit}
        title="Open Git & Team Panel (Ctrl+Shift+G)"
      >
        ⎇ {gitSummary.branch || 'detached'}
        {#if gitSummary.ahead > 0}↑{gitSummary.ahead}{/if}
        {#if gitSummary.behind > 0}↓{gitSummary.behind}{/if}
      </button>
    {/if}
    {#if activePR}
      <button
        type="button"
        class="pr-btn"
        onclick={onOpenGit}
        title={`Active review: #${activePR.number} ${activePR.title}`}
      >
        PR #{activePR.number}{activeFileCommentCount > 0 ? ` · 💬${activeFileCommentCount}` : ''}
      </button>
    {/if}
    {#if activeTab}
      <span class="filepath" title={activeTab.path}>{activeTab.path}</span>
      {#if activeTab.dirty}
        <span class="dirty-tag">Unsaved</span>
      {:else if activeTab.externallyModified}
        <span class="external-tag">Changed on disk</span>
      {:else}
        <span class="saved-tag">Saved</span>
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
      class:active={scrollSyncEnabled}
      onclick={onToggleScrollSync}
      title="Toggle synchronized editor/preview scrolling"
    >
      Sync: {scrollSyncEnabled ? 'ON' : 'OFF'}
    </button>

    <button
      type="button"
      class="status-btn"
      class:active={showPreview}
      onclick={onTogglePreview}
      title="Toggle live preview pane (Ctrl+\)"
    >
      Preview
    </button>

    {#if activeTab}
      <button
        type="button"
        class="status-btn"
        onclick={onOpenExport}
        title="Export active document as HTML or PDF (Ctrl+E)"
      >
        Export
      </button>
    {/if}

    <button
      type="button"
      class="status-btn"
      class:active={licenseStatus.valid}
      onclick={() => onOpenSettings('license')}
      title="Enterprise License & Auto-Updater"
    >
      {licenseStatus.valid ? `★ ${licenseStatus.license?.organization || 'Enterprise'}` : `v${appVersion}`}
    </button>

    <button
      type="button"
      class="status-btn"
      onclick={onOpenCommands}
      title="Open Command Palette (Ctrl+Shift+P)"
    >
      ⌘ Palette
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
    padding: 0 10px;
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
    gap: 8px;
    min-width: 0;
  }

  .workspace {
    color: var(--accent);
    font-weight: 600;
  }

  .filepath {
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 340px;
  }

  .dirty-tag {
    color: var(--dirty);
    font-weight: 500;
  }

  .saved-tag {
    color: var(--success);
    opacity: 0.85;
  }

  .external-tag {
    color: #fb923c;
    font-weight: 500;
  }

  .toast {
    color: var(--accent);
    margin-left: 6px;
  }

  .metric {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text-muted);
  }

  .sep {
    color: var(--border-strong);
  }

  .status-btn {
    background: transparent;
    border: 1px solid transparent;
    border-radius: 4px;
    padding: 1px 6px;
    font-size: 11px;
    cursor: pointer;
    color: var(--text-muted);
    transition: background 120ms ease, color 120ms ease;
  }

  .status-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .status-btn.active {
    color: var(--accent);
    background: var(--accent-soft);
  }

  .branch-btn,
  .pr-btn {
    background: transparent;
    border: 1px solid transparent;
    border-radius: 4px;
    padding: 1px 6px;
    font-family: var(--font-mono);
    font-size: 11px;
    cursor: pointer;
    color: var(--text-secondary);
  }

  .branch-btn:hover,
  .pr-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .pr-btn {
    color: var(--accent);
    background: var(--accent-soft);
  }
</style>
