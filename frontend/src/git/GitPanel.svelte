<script lang="ts">
  import type {
    CreatePRRequest,
    GitBranchInfo,
    GitCommitInfo,
    GitFileStatus,
    GitRepoSummary,
    PullRequest,
    ReviewComment,
    ReviewRemoteInfo,
    TeamConfig,
  } from '../lib/types';

  interface Props {
    summary: GitRepoSummary;
    branches: GitBranchInfo[];
    commits: GitCommitInfo[];
    busy: boolean;
    teamConfig: TeamConfig | null;
    reviewRemote: ReviewRemoteInfo | null;
    pullRequests: PullRequest[];
    activePR: PullRequest | null;
    reviewComments: ReviewComment[];
    reviewsLoading: boolean;
    activeFilePath: string | null;
    activeCursorLine: number;
    onRefreshGit: () => Promise<void>;
    onStageFile: (path: string) => Promise<void>;
    onStageAll: () => Promise<void>;
    onUnstageFile: (path: string) => Promise<void>;
    onUnstageAll: () => Promise<void>;
    onDiscardFile: (path: string) => Promise<void>;
    onCommit: (msg: string) => Promise<boolean>;
    onPull: () => Promise<void>;
    onPush: () => Promise<void>;
    onCreateBranch: (name: string, checkout: boolean) => Promise<boolean>;
    onCheckoutBranch: (name: string) => Promise<void>;
    onOpenDiff: (path: string, staged: boolean) => Promise<void>;
    onOpenFileAtLine: (path: string, line: number) => Promise<void>;
    onInitTeamWorkspace: (name: string) => Promise<void>;
    onSaveTeamConfig: (cfg: TeamConfig) => Promise<void>;
    onSaveReviewToken: (host: string, token: string) => Promise<void>;
    onLoadPRs: (state: string) => Promise<void>;
    onCreatePR: (req: CreatePRRequest) => Promise<PullRequest | null>;
    onSelectPR: (pr: PullRequest | null) => Promise<void>;
    onAddReviewComment: (prNumber: number, path: string, line: number, body: string) => Promise<boolean>;
  }

  let {
    summary,
    branches,
    commits,
    busy,
    teamConfig,
    reviewRemote,
    pullRequests,
    activePR,
    reviewComments,
    reviewsLoading,
    activeFilePath,
    activeCursorLine,
    onRefreshGit,
    onStageFile,
    onStageAll,
    onUnstageFile,
    onUnstageAll,
    onDiscardFile,
    onCommit,
    onPull,
    onPush,
    onCreateBranch,
    onCheckoutBranch,
    onOpenDiff,
    onOpenFileAtLine,
    onInitTeamWorkspace,
    onSaveTeamConfig,
    onSaveReviewToken,
    onLoadPRs,
    onCreatePR,
    onSelectPR,
    onAddReviewComment,
  }: Props = $props();

  let subTab = $state<'changes' | 'reviews' | 'team'>('changes');

  // Changes & Branch state
  let commitMessage = $state('');
  let showNewBranch = $state(false);
  let newBranchName = $state('');

  // Reviews state
  let showTokenBox = $state(false);
  let tokenInput = $state('');
  let showCreatePR = $state(false);
  let prTitle = $state('');
  let prDescription = $state('');
  let prTarget = $state('main');
  let prDraft = $state(false);
  let newCommentBody = $state('');

  // Team config edit state
  let teamNameInput = $state('');
  let tabSizeInput = $state(2);
  let insertSpacesInput = $state(true);
  let lineWrapInput = $state(true);
  let trimWsInput = $state(true);
  let finalNewlineInput = $state(true);
  let exportThemeInput = $state('light');
  let exportPageSizeInput = $state('A4');
  let exportAuthorInput = $state('');
  let exportCustomCssInput = $state('');
  let reviewProviderInput = $state('');
  let reviewBaseUrlInput = $state('');
  let reviewTargetInput = $state('main');

  $effect(() => {
    if (teamConfig) {
      teamNameInput = teamConfig.name ?? '';
      tabSizeInput = teamConfig.formatting.tabSize;
      insertSpacesInput = teamConfig.formatting.insertSpaces;
      lineWrapInput = teamConfig.formatting.lineWrapping;
      trimWsInput = teamConfig.formatting.trimTrailingWhitespace;
      finalNewlineInput = teamConfig.formatting.insertFinalNewline;
      exportThemeInput = teamConfig.export.theme;
      exportPageSizeInput = teamConfig.export.pageSize;
      exportAuthorInput = teamConfig.export.author ?? '';
      exportCustomCssInput = teamConfig.export.customCss ?? '';
      reviewProviderInput = teamConfig.review.provider ?? '';
      reviewBaseUrlInput = teamConfig.review.baseUrl ?? '';
      reviewTargetInput = teamConfig.review.defaultTarget ?? 'main';
      prTarget = teamConfig.review.defaultTarget || 'main';
    }
  });

  let stagedFiles = $derived(summary.files.filter((f) => f.staged));
  let unstagedFiles = $derived(summary.files.filter((f) => f.unstaged || f.untracked));

  function badgeFor(f: GitFileStatus, stagedView: boolean): { label: string; cls: string } {
    if (f.conflict) return { label: 'U', cls: 'del' };
    if (f.untracked) return { label: '?', cls: 'add' };
    const ch = stagedView ? f.index : f.workDir;
    switch (ch) {
      case 'A':
        return { label: 'A', cls: 'add' };
      case 'D':
        return { label: 'D', cls: 'del' };
      case 'R':
        return { label: 'R', cls: 'mod' };
      default:
        return { label: 'M', cls: 'mod' };
    }
  }

  async function submitCommit() {
    if (!commitMessage.trim() || stagedFiles.length === 0) return;
    const ok = await onCommit(commitMessage);
    if (ok) commitMessage = '';
  }

  async function submitNewBranch(e: SubmitEvent) {
    e.preventDefault();
    if (!newBranchName.trim()) return;
    const ok = await onCreateBranch(newBranchName.trim(), true);
    if (ok) {
      newBranchName = '';
      showNewBranch = false;
    }
  }

  async function submitToken(e: SubmitEvent) {
    e.preventDefault();
    if (!reviewRemote) return;
    const tokenHost = reviewRemote.apiHost || reviewRemote.host;
    await onSaveReviewToken(tokenHost, tokenInput);
    tokenInput = '';
    showTokenBox = false;
    await onLoadPRs('open');
  }

  async function submitCreatePR(e: SubmitEvent) {
    e.preventDefault();
    if (!prTitle.trim() || !summary.branch) return;
    const created = await onCreatePR({
      title: prTitle.trim(),
      description: prDescription.trim(),
      sourceBranch: summary.branch,
      targetBranch: prTarget.trim() || 'main',
      draft: prDraft,
    });
    if (created) {
      prTitle = '';
      prDescription = '';
      prDraft = false;
      showCreatePR = false;
    }
  }

  async function submitInlineComment(e: SubmitEvent) {
    e.preventDefault();
    if (!activePR || !activeFilePath || !newCommentBody.trim()) return;
    const ok = await onAddReviewComment(activePR.number, activeFilePath, activeCursorLine, newCommentBody.trim());
    if (ok) newCommentBody = '';
  }

  async function submitTeamConfig(e: SubmitEvent) {
    e.preventDefault();
    if (!teamConfig) return;
    await onSaveTeamConfig({
      ...teamConfig,
      name: teamNameInput.trim(),
      formatting: {
        ...teamConfig.formatting,
        tabSize: Number(tabSizeInput) || 2,
        insertSpaces: insertSpacesInput,
        lineWrapping: lineWrapInput,
        trimTrailingWhitespace: trimWsInput,
        insertFinalNewline: finalNewlineInput,
      },
      export: {
        ...teamConfig.export,
        theme: exportThemeInput,
        pageSize: exportPageSizeInput,
        author: exportAuthorInput.trim(),
        customCss: exportCustomCssInput.trim(),
      },
      review: {
        provider: reviewProviderInput.trim(),
        baseUrl: reviewBaseUrlInput.trim(),
        defaultTarget: reviewTargetInput.trim() || 'main',
      },
    });
  }
</script>

<aside class="panel">
  <div class="panel-header">
    <div class="panel-title">
      <span class="label">GIT &amp; TEAM</span>
      <span class="sub">
        {#if summary.isRepo}
          ⎇ {summary.branch || 'detached'}
        {:else}
          No Git Repo
        {/if}
      </span>
    </div>
    <button
      type="button"
      class="icon-btn"
      disabled={busy}
      title="Refresh Git status"
      onclick={() => void onRefreshGit()}
    >
      ↻
    </button>
  </div>

  <div class="sub-tabs">
    <button type="button" class:active={subTab === 'changes'} onclick={() => (subTab = 'changes')}>
      Changes {summary.files.length > 0 ? `(${summary.files.length})` : ''}
    </button>
    <button
      type="button"
      class:active={subTab === 'reviews'}
      onclick={() => {
        subTab = 'reviews';
        if (pullRequests.length === 0 && reviewRemote) void onLoadPRs('open');
      }}
    >
      Reviews
    </button>
    <button type="button" class:active={subTab === 'team'} onclick={() => (subTab = 'team')}>
      Team
    </button>
  </div>

  {#if subTab === 'changes'}
    {#if !summary.gitAvailable}
      <div class="empty-msg">System <code>git</code> binary not found on PATH.</div>
    {:else if !summary.isRepo}
      <div class="empty-msg">
        Current workspace is not a Git repository. Open a Git-tracked folder or run <code>git init</code>.
      </div>
    {:else}
      <div class="git-toolbar">
        <div class="branch-row">
          <select
            class="branch-select"
            value={summary.branch}
            disabled={busy}
            onchange={(e) => void onCheckoutBranch((e.currentTarget as HTMLSelectElement).value)}
            aria-label="Switch Git branch"
          >
            {#each branches as b (b.name)}
              <option value={b.name}>{b.name}</option>
            {/each}
          </select>
          <button
            type="button"
            class="small-btn"
            title="Create new branch"
            onclick={() => (showNewBranch = !showNewBranch)}
          >
            +Br
          </button>
        </div>

        {#if showNewBranch}
          <form class="inline-form" onsubmit={submitNewBranch}>
            <input bind:value={newBranchName} placeholder="feat/docs-update" class="mono" />
            <button type="submit" class="small-btn accent" disabled={busy}>Create</button>
          </form>
        {/if}

        <div class="sync-row">
          <button type="button" class="small-btn" disabled={busy} onclick={() => void onPull()}>
            ↓ Pull {summary.behind > 0 ? `(${summary.behind})` : ''}
          </button>
          <button type="button" class="small-btn" disabled={busy} onclick={() => void onPush()}>
            ↑ Push {summary.ahead > 0 ? `(${summary.ahead})` : ''}
          </button>
        </div>
      </div>

      <div class="commit-box">
        <textarea
          bind:value={commitMessage}
          rows="2"
          placeholder="Commit message (Ctrl+Enter to commit)..."
          onkeydown={(e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
              e.preventDefault();
              void submitCommit();
            }
          }}
        ></textarea>
        <button
          type="button"
          class="commit-btn"
          disabled={busy || !commitMessage.trim() || stagedFiles.length === 0}
          onclick={() => void submitCommit()}
        >
          Commit Staged ({stagedFiles.length})
        </button>
      </div>

      <div class="scroll-area">
        <!-- Staged Files -->
        <div class="section">
          <div class="section-head">
            <span>STAGED ({stagedFiles.length})</span>
            {#if stagedFiles.length > 0}
              <button type="button" class="link-btn" onclick={() => void onUnstageAll()}>Unstage All</button>
            {/if}
          </div>
          {#if stagedFiles.length === 0}
            <div class="muted-note">No staged changes.</div>
          {:else}
            {#each stagedFiles as f (f.path)}
              {@const b = badgeFor(f, true)}
              <div class="file-row">
                <button
                  type="button"
                  class="file-main"
                  title={`Inspect staged diff: ${f.path}`}
                  onclick={() => void onOpenDiff(f.path, true)}
                >
                  <span class={`st-badge ${b.cls}`}>{b.label}</span>
                  <span class="file-path">{f.path}</span>
                </button>
                <div class="file-btns">
                  <button
                    type="button"
                    class="tiny-btn"
                    title="Unstage file"
                    onclick={() => void onUnstageFile(f.path)}
                  >
                    −
                  </button>
                </div>
              </div>
            {/each}
          {/if}
        </div>

        <!-- Unstaged / Untracked Files -->
        <div class="section">
          <div class="section-head">
            <span>CHANGES ({unstagedFiles.length})</span>
            {#if unstagedFiles.length > 0}
              <button type="button" class="link-btn" onclick={() => void onStageAll()}>Stage All</button>
            {/if}
          </div>
          {#if unstagedFiles.length === 0}
            <div class="muted-note">Working tree clean.</div>
          {:else}
            {#each unstagedFiles as f (f.path)}
              {@const b = badgeFor(f, false)}
              <div class="file-row">
                <button
                  type="button"
                  class="file-main"
                  title={`Inspect side-by-side diff: ${f.path}`}
                  onclick={() => void onOpenDiff(f.path, false)}
                >
                  <span class={`st-badge ${b.cls}`}>{b.label}</span>
                  <span class="file-path">{f.path}</span>
                </button>
                <div class="file-btns">
                  {#if !f.untracked}
                    <button
                      type="button"
                      class="tiny-btn danger"
                      title="Discard working-tree changes"
                      onclick={() => {
                        if (window.confirm(`Discard all uncommitted working-tree changes in "${f.path}"?`)) {
                          void onDiscardFile(f.path);
                        }
                      }}
                    >
                      ↺
                    </button>
                  {/if}
                  <button
                    type="button"
                    class="tiny-btn accent"
                    title="Stage file"
                    onclick={() => void onStageFile(f.path)}
                  >
                    +
                  </button>
                </div>
              </div>
            {/each}
          {/if}
        </div>

        <!-- Recent Commits -->
        {#if commits.length > 0}
          <div class="section">
            <div class="section-head">
              <span>RECENT COMMITS</span>
            </div>
            {#each commits.slice(0, 6) as c (c.hash)}
              <div class="commit-item" title={`${c.hash}\n${c.author} · ${c.date}`}>
                <span class="hash">{c.shortHash}</span>
                <span class="subj">{c.subject}</span>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  {:else if subTab === 'reviews'}
    <div class="scroll-area">
      {#if !reviewRemote}
        <div class="empty-msg">
          No GitHub or GitLab remote URL detected. Add an <code>origin</code> remote to enable PR/MR reviews.
        </div>
      {:else}
        <div class="remote-card">
          <div class="remote-top">
            <span class="provider-pill">{reviewRemote.provider.toUpperCase()}</span>
            <span class="remote-path" title={reviewRemote.webUrl}>{reviewRemote.projectPath}</span>
          </div>
          <div class="remote-actions">
            <span class="token-state" class:ok={reviewRemote.hasToken}>
              {reviewRemote.hasToken ? '✓ Token configured' : 'No API token'}
            </span>
            <button type="button" class="link-btn" onclick={() => (showTokenBox = !showTokenBox)}>
              {showTokenBox ? 'Close' : 'Set Token'}
            </button>
            <button type="button" class="link-btn" onclick={() => void onLoadPRs('open')}>
              Reload
            </button>
          </div>

          {#if showTokenBox}
            <form class="token-form" onsubmit={submitToken}>
              {#if reviewRemote.crossHostOverride}
                <div class="token-hint" style="color: var(--dirty);">
                  Notice: <code>.doceditor/config.yaml</code> overrides API host to <code>{reviewRemote.apiHost || reviewRemote.host}</code>.
                </div>
              {/if}
              <input
                type="password"
                bind:value={tokenInput}
                placeholder={`Personal Access Token for ${reviewRemote.apiHost || reviewRemote.host}`}
                class="mono"
              />
              <div class="token-hint">Stored locally in user config (0600), never in Git.</div>
              <div class="row-end">
                <button type="submit" class="small-btn accent">Save Token</button>
              </div>
            </form>
          {/if}
        </div>

        <div class="pr-bar">
          <button
            type="button"
            class="small-btn accent"
            onclick={() => (showCreatePR = !showCreatePR)}
          >
            {showCreatePR ? 'Cancel' : `+ Open ${reviewRemote.provider === 'gitlab' ? 'MR' : 'PR'}`}
          </button>
        </div>

        {#if showCreatePR}
          <form class="pr-form" onsubmit={submitCreatePR}>
            <input bind:value={prTitle} placeholder="Title (e.g. docs: update architecture spec)" />
            <div class="row-2">
              <input value={summary.branch} disabled title="Source branch" class="mono" />
              <input bind:value={prTarget} placeholder="Target branch (main)" class="mono" />
            </div>
            <textarea bind:value={prDescription} rows="3" placeholder="Description..."></textarea>
            <label class="check-line">
              <input type="checkbox" bind:checked={prDraft} />
              <span>Open as Draft</span>
            </label>
            <button type="submit" class="commit-btn" disabled={reviewsLoading || !prTitle.trim()}>
              Create {reviewRemote.provider === 'gitlab' ? 'Merge Request' : 'Pull Request'}
            </button>
          </form>
        {/if}

        {#if activePR}
          <div class="active-pr-card">
            <div class="active-pr-head">
              <strong>#{activePR.number} {activePR.title}</strong>
              <button type="button" class="link-btn" onclick={() => void onSelectPR(null)}>
                ← All
              </button>
            </div>
            <div class="pr-meta">
              <code>{activePR.sourceBranch}</code> → <code>{activePR.targetBranch}</code> · @{activePR.author}
            </div>

            {#if activeFilePath}
              <form class="comment-form" onsubmit={submitInlineComment}>
                <div class="comment-target">
                  Comment on <code>{activeFilePath}:{activeCursorLine}</code>
                </div>
                <textarea
                  bind:value={newCommentBody}
                  rows="2"
                  placeholder="Write an inline review comment..."
                ></textarea>
                <button
                  type="submit"
                  class="small-btn accent"
                  disabled={!newCommentBody.trim() || !reviewRemote.hasToken}
                >
                  Post Line Comment
                </button>
              </form>
            {/if}

            <div class="section-head">
              <span>INLINE COMMENTS ({reviewComments.length})</span>
            </div>
            {#if reviewComments.length === 0}
              <div class="muted-note">No line-anchored review comments on this request yet.</div>
            {:else}
              {#each reviewComments as c (c.id)}
                <button
                  type="button"
                  class="review-item"
                  onclick={() => void onOpenFileAtLine(c.path, c.line)}
                >
                  <div class="review-item-top">
                    <span class="review-loc">{c.path}:{c.line}</span>
                    <span class="review-author">@{c.author}</span>
                  </div>
                  <div class="review-text">{c.body}</div>
                </button>
              {/each}
            {/if}
          </div>
        {:else}
          <div class="section-head">
            <span>OPEN {reviewRemote.provider === 'gitlab' ? 'MERGE' : 'PULL'} REQUESTS ({pullRequests.length})</span>
          </div>
          {#if reviewsLoading}
            <div class="muted-note">Loading from {reviewRemote.host}...</div>
          {:else if pullRequests.length === 0}
            <div class="muted-note">No open requests found.</div>
          {:else}
            {#each pullRequests as pr (pr.number)}
              <button
                type="button"
                class="pr-item"
                onclick={() => void onSelectPR(pr)}
              >
                <div class="pr-item-title">
                  <span class="pr-num">#{pr.number}</span>
                  <span>{pr.title}</span>
                </div>
                <div class="pr-meta">
                  <code>{pr.sourceBranch}</code> → <code>{pr.targetBranch}</code> · @{pr.author}
                </div>
              </button>
            {/each}
          {/if}
        {/if}
      {/if}
    </div>
  {:else}
    <!-- Team Workspace (.doceditor/) -->
    <div class="scroll-area">
      {#if !teamConfig || !teamConfig.initialized}
        <div class="team-init-card">
          <div class="team-init-title">Shared Git Workspace (<code>.doceditor/</code>)</div>
          <p class="team-init-desc">
            Store shared team snippets, export CSS templates, and formatting rules directly inside your Git repository — zero sync server required.
          </p>
          <button
            type="button"
            class="commit-btn"
            onclick={() => void onInitTeamWorkspace(teamConfig?.name || 'Team Docs')}
          >
            Initialize .doceditor/ Folder
          </button>
        </div>
      {:else}
        <form class="team-form" onsubmit={submitTeamConfig}>
          <div class="team-stats">
            <span>Snippets: <strong>{teamConfig.teamSnippetCount}</strong></span>
            <span>Templates: <strong>{teamConfig.templates.length}</strong></span>
          </div>

          <label class="field">
            <span>Workspace / Team Name</span>
            <input bind:value={teamNameInput} />
          </label>

          <div class="section-head"><span>FORMATTING RULES</span></div>
          <div class="row-2">
            <label class="field">
              <span>Tab Size</span>
              <input type="number" min="1" max="8" bind:value={tabSizeInput} />
            </label>
            <label class="field">
              <span>Default Export Theme</span>
              <select bind:value={exportThemeInput}>
                <option value="light">Light</option>
                <option value="dark">Dark</option>
              </select>
            </label>
          </div>

          <label class="check-line">
            <input type="checkbox" bind:checked={insertSpacesInput} />
            <span>Insert spaces for indentation</span>
          </label>
          <label class="check-line">
            <input type="checkbox" bind:checked={lineWrapInput} />
            <span>Enable editor line wrapping</span>
          </label>
          <label class="check-line">
            <input type="checkbox" bind:checked={trimWsInput} />
            <span>Trim trailing whitespace on save</span>
          </label>
          <label class="check-line">
            <input type="checkbox" bind:checked={finalNewlineInput} />
            <span>Ensure final newline on save</span>
          </label>

          <div class="section-head"><span>EXPORT DEFAULTS</span></div>
          <div class="row-2">
            <label class="field">
              <span>Page Size</span>
              <select bind:value={exportPageSizeInput}>
                <option value="A4">A4</option>
                <option value="Letter">Letter</option>
              </select>
            </label>
            <label class="field">
              <span>Default Author</span>
              <input bind:value={exportAuthorInput} placeholder="Docs Team" />
            </label>
          </div>
          <label class="field">
            <span>Template CSS (.doceditor/templates/)</span>
            <input bind:value={exportCustomCssInput} placeholder="team-print.css" class="mono" />
          </label>

          {#if teamConfig.templates.length > 0}
            <div class="template-list">
              {#each teamConfig.templates as tpl (tpl)}
                <button
                  type="button"
                  class="tpl-chip"
                  onclick={() => void onOpenFileAtLine(`.doceditor/templates/${tpl}`, 1)}
                >
                  Edit {tpl}
                </button>
              {/each}
            </div>
          {/if}

          <div class="section-head"><span>REVIEW PROVIDER (OPTIONAL)</span></div>
          <div class="row-2">
            <label class="field">
              <span>Provider</span>
              <select bind:value={reviewProviderInput}>
                <option value="">Auto-detect</option>
                <option value="github">GitHub</option>
                <option value="gitlab">GitLab</option>
              </select>
            </label>
            <label class="field">
              <span>Target Branch</span>
              <input bind:value={reviewTargetInput} placeholder="main" class="mono" />
            </label>
          </div>
          <label class="field">
            <span>Self-Hosted API Base URL</span>
            <input bind:value={reviewBaseUrlInput} placeholder="https://gitlab.company.com/api/v4" class="mono" />
          </label>

          <button type="submit" class="commit-btn">Save .doceditor/config.yaml</button>
        </form>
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
    font-size: 12px;
    color: var(--accent);
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .icon-btn {
    background: transparent;
    border: 1px solid var(--border-subtle);
    color: var(--text-secondary);
    border-radius: 4px;
    padding: 3px 7px;
    font-size: 11px;
    cursor: pointer;
  }

  .icon-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .sub-tabs {
    display: grid;
    grid-template-columns: 1.2fr 1fr 0.9fr;
    border-bottom: 1px solid var(--border-subtle);
    background: var(--bg-panel);
    flex-shrink: 0;
  }

  .sub-tabs button {
    background: transparent;
    border: none;
    border-bottom: 2px solid transparent;
    padding: 7px 4px;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--text-muted);
    cursor: pointer;
  }

  .sub-tabs button.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }

  .git-toolbar {
    padding: 8px;
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex-shrink: 0;
  }

  .branch-row,
  .sync-row,
  .inline-form {
    display: flex;
    gap: 5px;
  }

  .branch-select {
    flex: 1;
    min-width: 0;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 5px 7px;
    font-size: 11.5px;
    font-family: var(--font-mono);
    color: var(--text-primary);
  }

  .inline-form input {
    flex: 1;
    min-width: 0;
    background: var(--bg-input);
    border: 1px solid var(--accent);
    border-radius: 6px;
    padding: 5px 7px;
    font-size: 11.5px;
  }

  .sync-row .small-btn {
    flex: 1;
  }

  .small-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 5px 8px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .small-btn:hover:not(:disabled) {
    color: var(--text-primary);
    border-color: var(--accent);
  }

  .small-btn.accent {
    background: var(--accent-soft);
    border-color: var(--accent-border);
    color: var(--accent);
  }

  .commit-box {
    padding: 9px;
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 7px;
    flex-shrink: 0;
  }

  .commit-box textarea,
  .pr-form textarea,
  .comment-form textarea {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    padding: 7px 9px;
    font-size: 12px;
    color: var(--text-primary);
    resize: vertical;
  }

  .commit-box textarea:focus,
  .pr-form textarea:focus,
  .comment-form textarea:focus {
    border-color: var(--accent);
  }

  .commit-btn {
    width: 100%;
    background: var(--accent);
    border: 1px solid var(--accent);
    border-radius: 7px;
    padding: 7px 10px;
    font-size: 12px;
    font-weight: 600;
    color: var(--text-on-accent);
    cursor: pointer;
    transition: background 110ms ease;
  }

  .commit-btn:hover:not(:disabled) {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .commit-btn:disabled {
    opacity: 0.42;
    cursor: not-allowed;
  }

  .scroll-area {
    flex: 1;
    overflow-y: auto;
    padding: 8px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.08em;
    color: var(--text-muted);
    padding: 2px 2px;
  }

  .link-btn {
    background: transparent;
    border: none;
    color: var(--accent);
    font-size: 11px;
    cursor: pointer;
    padding: 0;
  }

  .link-btn:hover {
    text-decoration: underline;
  }

  .muted-note,
  .empty-msg {
    font-size: 11.5px;
    color: var(--text-muted);
    padding: 6px 4px;
    line-height: 1.5;
  }

  .empty-msg {
    padding: 18px 10px;
    text-align: center;
  }

  .empty-msg code {
    font-family: var(--font-mono);
    color: var(--accent);
  }

  .file-row {
    display: flex;
    align-items: center;
    gap: 4px;
    border-radius: 4px;
    padding: 2px 4px;
  }

  .file-row:hover {
    background: var(--bg-hover);
  }

  .file-main {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: none;
    display: flex;
    align-items: center;
    gap: 6px;
    text-align: left;
    cursor: pointer;
    padding: 3px 2px;
  }

  .st-badge {
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
    width: 16px;
    text-align: center;
    border-radius: 3px;
    flex-shrink: 0;
  }

  .st-badge.add { color: var(--success); }
  .st-badge.mod { color: var(--dirty); }
  .st-badge.del { color: var(--danger); }

  .file-path {
    font-size: 12px;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .file-btns {
    display: flex;
    gap: 2px;
    flex-shrink: 0;
  }

  .tiny-btn {
    width: 20px;
    height: 20px;
    border-radius: 4px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    color: var(--text-secondary);
    font-size: 12px;
    line-height: 1;
    cursor: pointer;
  }

  .tiny-btn.accent:hover {
    border-color: var(--accent);
    color: var(--accent);
  }

  .tiny-btn.danger:hover {
    border-color: var(--danger);
    color: var(--danger);
  }

  .commit-item {
    display: flex;
    align-items: baseline;
    gap: 6px;
    font-size: 11.5px;
    padding: 2px 4px;
  }

  .hash {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--accent);
    flex-shrink: 0;
  }

  .subj {
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .remote-card,
  .active-pr-card,
  .team-init-card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 9px;
    padding: 10px 11px;
    display: flex;
    flex-direction: column;
    gap: 7px;
    box-shadow: var(--shadow-card);
  }

  .remote-top {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .provider-pill {
    font-family: var(--font-mono);
    font-size: 9.5px;
    font-weight: 700;
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--accent-soft);
    color: var(--accent);
    flex-shrink: 0;
  }

  .remote-path {
    font-family: var(--font-mono);
    font-size: 11.5px;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .remote-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11px;
    gap: 6px;
  }

  .token-state {
    color: var(--dirty);
  }

  .token-state.ok {
    color: var(--success);
  }

  .token-form,
  .pr-form,
  .comment-form,
  .team-form {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .token-form input,
  .pr-form input,
  .field input,
  .field select {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 6px 8px;
    font-size: 12px;
    color: var(--text-primary);
  }

  .token-hint {
    font-size: 10.5px;
    color: var(--text-muted);
  }

  .row-end {
    display: flex;
    justify-content: flex-end;
  }

  .row-2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  .pr-bar {
    display: flex;
  }

  .pr-bar button {
    width: 100%;
  }

  .pr-item,
  .review-item {
    width: 100%;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 6px;
    padding: 8px 9px;
    text-align: left;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .pr-item:hover,
  .review-item:hover {
    border-color: var(--accent);
  }

  .pr-item-title {
    font-size: 12px;
    font-weight: 600;
    color: var(--text-primary);
    display: flex;
    gap: 5px;
  }

  .pr-num {
    color: var(--accent);
    font-family: var(--font-mono);
  }

  .pr-meta {
    font-size: 11px;
    color: var(--text-muted);
  }

  .pr-meta code,
  .comment-target code {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--text-secondary);
  }

  .active-pr-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 6px;
    font-size: 12.5px;
    color: var(--text-primary);
  }

  .comment-target {
    font-size: 11px;
    color: var(--text-muted);
  }

  .review-item-top {
    display: flex;
    justify-content: space-between;
    gap: 6px;
    font-size: 11px;
  }

  .review-loc {
    font-family: var(--font-mono);
    color: var(--accent);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .review-author {
    color: var(--text-muted);
    flex-shrink: 0;
  }

  .review-text {
    font-size: 11.5px;
    color: var(--text-secondary);
    line-height: 1.4;
    white-space: pre-wrap;
  }

  .team-init-title {
    font-size: 13px;
    font-weight: 650;
    color: var(--text-primary);
  }

  .team-init-desc {
    margin: 0;
    font-size: 12px;
    color: var(--text-muted);
    line-height: 1.5;
  }

  .team-stats {
    display: flex;
    gap: 12px;
    padding: 6px 8px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 5px;
    font-size: 11.5px;
    color: var(--text-secondary);
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11px;
    color: var(--text-muted);
  }

  .check-line {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 11.5px;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .template-list {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
  }

  .tpl-chip {
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    padding: 3px 7px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--accent);
    cursor: pointer;
  }

  .mono {
    font-family: var(--font-mono);
  }
</style>
