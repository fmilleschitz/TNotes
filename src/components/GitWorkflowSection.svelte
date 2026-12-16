<script lang="ts">
  import Icons from './Icons.svelte';

  type WorkflowId = 'git' | 'team' | 'reviews';
  let active = $state<WorkflowId>('git');

  const workflows: {
    id: WorkflowId;
    title: string;
    summary: string;
    points: string[];
  }[] = [
    {
      id: 'git',
      title: 'Local Git and side-by-side diffs',
      summary: 'Invokes your local git CLI with zero CGO so your credentials and keys already work.',
      points: [
        'Inherits your OS Credential Manager, SSH keys, and GPG commit signing automatically.',
        'Stage or unstage files, discard edits, switch or create branches, commit with Ctrl+Enter, and track ahead/behind status.',
        'Inspect Working Tree or Staged changes side by side in @codemirror/merge with Lezer syntax highlighting.',
      ],
    },
    {
      id: 'team',
      title: 'Shared .doceditor/ team workspaces',
      summary: 'Commit team snippets, formatting rules, and export stylesheets straight into Git.',
      points: [
        'Workspace snippets in .doceditor/snippets/ override personal snippets so everyone shares the same ADR and API templates.',
        'Formatting rules (tabSize, lineWrapping, trimTrailingWhitespace, insertFinalNewline) apply live in the editor and on save.',
        'Custom print CSS templates flow directly into HTML and headless PDF exports.',
      ],
    },
    {
      id: 'reviews',
      title: 'GitHub and GitLab inline reviews',
      summary: 'Open pull or merge requests and read line comments right beside your Markdown.',
      points: [
        'Auto-detects HTTPS and SSH remotes, including self-hosted GitHub Enterprise and GitLab instances.',
        'Stores Personal Access Tokens outside the repository in 0600 local user config.',
        'Displays inline review comment threads inside CodeMirror 6 with gutter indicators and jump-to-line navigation.',
      ],
    },
  ];
</script>

<section id="workflows" class="band">
  <div class="wrap">
    <div class="band-intro">
      <h2 class="band-heading">Keep your docs in Git, not a vendor cloud</h2>
      <p class="band-copy">
        Versioning, permissions, backups, and peer reviews already work on the Git hosting your team
        uses. TNotes treats the repository itself as the workspace.
      </p>
    </div>

    <div class="wf-grid">
      <div class="wf-tabs" role="tablist" aria-label="Git collaboration workflows">
        {#each workflows as wf}
          <button
            type="button"
            role="tab"
            aria-selected={active === wf.id}
            class="wf-tab"
            class:active={active === wf.id}
            onclick={() => (active = wf.id)}
          >
            <h3>{wf.title}</h3>
            <p class="wf-summary">{wf.summary}</p>

            {#if active === wf.id}
              <ul class="wf-list">
                {#each wf.points as pt}
                  <li>{pt}</li>
                {/each}
              </ul>
            {/if}
          </button>
        {/each}
      </div>

      <!-- High-contrast dark workspace specimen -->
      <div class="wf-specimen">
        {#if active === 'git'}
          <div class="sp-panel">
            <div class="sp-head">
              <span class="sp-title"><Icons name="git-branch" size={14} /> feat/katex-sync</span>
              <span class="sp-tag green">2 ahead, 0 behind</span>
            </div>

            <div class="sp-group">Staged changes (2)</div>
            <div class="sp-file">
              <span class="badge m">M</span>
              <span class="fpath">docs/architecture.md</span>
              <span class="fbtn">Diff</span>
            </div>
            <div class="sp-file">
              <span class="badge a">A</span>
              <span class="fpath">.doceditor/snippets/adr.md</span>
              <span class="fbtn">Diff</span>
            </div>

            <div class="sp-group">Working tree (1)</div>
            <div class="sp-file">
              <span class="badge m">M</span>
              <span class="fpath">internal/renderer/markdown.go</span>
              <span class="fbtn primary">Stage</span>
            </div>

            <div class="sp-commit">
              <div class="sp-commit-msg">docs: explain Goldmark data-line scroll sync</div>
              <div class="sp-commit-foot">
                <span class="sp-sign"><Icons name="lock" size={11} /> SSH and GPG inherited</span>
                <span class="sp-commit-btn">Commit (Ctrl+Enter)</span>
              </div>
            </div>
          </div>
        {:else if active === 'team'}
          <div class="sp-panel">
            <div class="sp-head">
              <span class="sp-title"><Icons name="folder" size={14} /> .doceditor/config.yaml</span>
              <span class="sp-tag blue">Versioned in Git</span>
            </div>

            <div class="sp-tree">
              <div class="t-root">.doceditor/</div>
              <div class="t-row active">├── config.yaml <span class="t-note">formatting and export defaults</span></div>
              <div class="t-row">├── snippets/adr.md <span class="t-note">shared !adr template</span></div>
              <div class="t-row">└── templates/team-print.css <span class="t-note">branded PDF cover and headers</span></div>
            </div>

            <pre class="sp-yaml"><code><span class="yk">workspaceName</span>: <span class="ys">"Core Platform Docs"</span>
<span class="yk">formatting</span>:
  <span class="yk">tabSize</span>: <span class="yn">2</span>
  <span class="yk">lineWrapping</span>: <span class="yb">true</span>
  <span class="yk">trimTrailingWhitespace</span>: <span class="yb">true</span>
  <span class="yk">insertFinalNewline</span>: <span class="yb">true</span>
<span class="yk">export</span>:
  <span class="yk">includeTOC</span>: <span class="yb">true</span>
  <span class="yk">pdfTemplate</span>: <span class="ys">"templates/team-print.css"</span></code></pre>
          </div>
        {:else}
          <div class="sp-panel">
            <div class="sp-head">
              <span class="sp-title"><Icons name="git-pr" size={14} /> GitHub PR #42</span>
              <span class="sp-tag blue">Token stored 0600</span>
            </div>

            <div class="sp-review">
              <div class="r-line"><span class="r-ln">41</span><code>## Offline Ed25519 verification</code></div>
              <div class="r-line hi">
                <span class="r-ln mark">42</span>
                <code>Public keys are embedded at build time via -ldflags.</code>
              </div>

              <div class="r-thread">
                <div class="r-head">
                  <span class="r-av">EL</span>
                  <strong>elena-sec</strong>
                  <span class="r-meta">Line 42 (GitHub REST v3)</span>
                </div>
                <p>
                  Should we also document the <code>TNOTES_LICENSE_PUBLIC_KEY</code> environment
                  variable for CI release pipelines?
                </p>
                <div class="r-reply">
                  <span class="r-av two">FM</span>
                  <span>Good catch — adding that row to the configuration table now.</span>
                </div>
              </div>

              <div class="r-line"><span class="r-ln">43</span><code>No network request occurs during license verification.</code></div>
            </div>
          </div>
        {/if}
      </div>
    </div>
  </div>
</section>

<style>
  .band-intro {
    margin-bottom: 44px;
  }

  .wf-grid {
    display: grid;
    grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr);
    gap: 36px;
    align-items: start;
  }

  .wf-tabs {
    min-width: 0;
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--rule);
  }

  .wf-tab {
    width: 100%;
    text-align: left;
    padding: 20px 18px 20px 20px;
    border: none;
    border-bottom: 1px solid var(--rule);
    border-left: 3px solid transparent;
    background: transparent;
    cursor: pointer;
    transition: background-color 0.16s ease, border-left-color 0.18s ease;
  }

  .wf-tab:hover {
    background: rgba(255, 255, 255, 0.03);
  }

  .wf-tab.active {
    background: var(--sheet);
    border-left-color: var(--cobalt);
  }

  .wf-tab h3 {
    margin: 0 0 5px 0;
    font-size: 1.05rem;
    font-weight: 600;
    color: var(--ink);
  }

  .wf-summary {
    margin: 0;
    font-size: 14px;
    color: var(--graphite);
  }

  .wf-list {
    margin: 14px 0 0 0;
    padding: 14px 0 0 18px;
    border-top: 1px solid var(--rule);
    display: flex;
    flex-direction: column;
    gap: 8px;
    font-size: 13.5px;
    line-height: 1.56;
    color: var(--graphite);
  }

  /* Specimen panel */
  .wf-specimen {
    min-width: 0;
    border-radius: 12px;
    background: #0f131c;
    color: #e2e8f0;
    border: 1px solid #283349;
    padding: 22px;
    min-height: 390px;
    box-shadow: 0 22px 52px -24px rgba(0, 0, 0, 0.72);
  }

  .sp-panel {
    display: flex;
    flex-direction: column;
    gap: 11px;
    animation: spSwap 0.22s ease;
  }

  @keyframes spSwap {
    from { opacity: 0; transform: translateY(4px); }
    to { opacity: 1; transform: translateY(0); }
  }

  .sp-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-bottom: 12px;
    border-bottom: 1px solid #1e2536;
    flex-wrap: wrap;
  }

  .sp-title {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: #f8fafc;
  }

  .sp-tag {
    font-size: 11.5px;
    padding: 2px 8px;
    border-radius: 5px;
  }

  .sp-tag.green {
    background: rgba(52, 211, 153, 0.14);
    color: #6ee7b7;
  }

  .sp-tag.blue {
    background: rgba(56, 189, 248, 0.14);
    color: #7dd3fc;
  }

  .sp-group {
    font-size: 11.5px;
    font-weight: 500;
    color: #94a3b8;
    margin-top: 4px;
  }

  .sp-file {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 11px;
    border-radius: 7px;
    background: #141925;
    border: 1px solid #1e2536;
    font-family: var(--font-mono);
    font-size: 12px;
  }

  .badge {
    width: 20px;
    height: 20px;
    border-radius: 4px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    font-weight: 600;
  }
  .badge.m { background: rgba(251, 191, 36, 0.16); color: #fbbf24; }
  .badge.a { background: rgba(52, 211, 153, 0.16); color: #34d399; }

  .fpath {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .fbtn {
    font-family: var(--font-sans);
    font-size: 11.5px;
    padding: 2px 8px;
    border-radius: 5px;
    background: rgba(255, 255, 255, 0.06);
    color: #cbd5e1;
  }

  .fbtn.primary {
    background: rgba(56, 189, 248, 0.16);
    color: #7dd3fc;
  }

  .sp-commit {
    margin-top: 8px;
    padding: 13px;
    border-radius: 8px;
    background: #0b0e14;
    border: 1px solid #263046;
    display: flex;
    flex-direction: column;
    gap: 11px;
  }

  .sp-commit-msg {
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: #f8fafc;
  }

  .sp-commit-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    font-size: 12px;
  }

  .sp-sign {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: #6ee7b7;
  }

  .sp-commit-btn {
    padding: 4px 10px;
    border-radius: 6px;
    background: var(--cobalt);
    color: var(--cobalt-ink);
    font-weight: 600;
  }

  /* Team tree & YAML */
  .sp-tree {
    padding: 12px 14px;
    border-radius: 8px;
    background: #141925;
    border: 1px solid #1e2536;
    font-family: var(--font-mono);
    font-size: 12px;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .t-root { color: #7dd3fc; font-weight: 600; }
  .t-row { color: #cbd5e1; }
  .t-row.active { color: #f8fafc; }
  .t-note { font-family: var(--font-sans); font-size: 11.5px; color: #64748b; margin-left: 8px; }

  .sp-yaml {
    margin: 0;
    padding: 14px 16px;
    border-radius: 8px;
    background: #0b0e14;
    border: 1px solid #1e2536;
    font-family: var(--font-mono);
    font-size: 12px;
    line-height: 1.72;
    overflow-x: auto;
  }

  .yk { color: #60a5fa; }
  .ys { color: #86efac; }
  .yn { color: #fbbf24; }
  .yb { color: #c084fc; }

  /* Review panel */
  .sp-review {
    display: flex;
    flex-direction: column;
    gap: 8px;
    font-family: var(--font-mono);
    font-size: 12px;
  }

  .r-line {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 10px;
    border-radius: 6px;
    color: #94a3b8;
  }

  .r-line.hi {
    background: rgba(56, 189, 248, 0.1);
    color: #f8fafc;
  }

  .r-ln {
    width: 24px;
    text-align: center;
    font-size: 11px;
    color: #64748b;
  }

  .r-ln.mark {
    border-radius: 4px;
    background: #38bdf8;
    color: #082f49;
    font-weight: 700;
  }

  .r-thread {
    margin: 2px 0 4px 24px;
    padding: 13px;
    border-radius: 8px;
    background: #141925;
    border: 1px solid #2b3650;
    font-family: var(--font-sans);
    display: flex;
    flex-direction: column;
    gap: 9px;
  }

  .r-head {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12.5px;
    color: #f8fafc;
    flex-wrap: wrap;
  }

  .r-av {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: #818cf8;
    color: #0f172a;
    font-size: 9.5px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .r-av.two {
    background: #38bdf8;
  }

  .r-meta {
    margin-left: auto;
    font-size: 11.5px;
    color: #94a3b8;
  }

  .r-thread p {
    margin: 0;
    font-size: 13px;
    line-height: 1.55;
    color: #cbd5e1;
  }

  .r-thread code {
    font-family: var(--font-mono);
    font-size: 11.5px;
    color: #7dd3fc;
  }

  .r-reply {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid #1e2536;
    font-size: 12.5px;
    color: #94a3b8;
  }

  @media (max-width: 960px) {
    .wf-grid {
      grid-template-columns: 1fr;
    }
    .wf-specimen {
      min-height: auto;
    }
  }
</style>
