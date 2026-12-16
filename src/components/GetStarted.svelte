<script lang="ts">
  import { BUILD_TABS, PROJECT } from '../data/content';
  import Icons from './Icons.svelte';

  let activeTabId = $state(BUILD_TABS[0].id);
  let copied = $state(false);

  let currentTab = $derived(BUILD_TABS.find((t) => t.id === activeTabId) ?? BUILD_TABS[0]);

  async function copyCommands() {
    try {
      await navigator.clipboard.writeText(currentTab.code);
    } catch {
      // Confirm visually even if clipboard access is restricted
    }
    copied = true;
    setTimeout(() => {
      copied = false;
    }, 1800);
  }
</script>

<section id="get-started" class="band">
  <div class="wrap">
    <div class="start-head">
      <h2 class="band-heading">Build from source</h2>
      <p class="band-copy">
        Clone the repository to run locally with live reload, compile a zero-CGO Windows NSIS
        installer, or start the Enterprise License Portal.
      </p>
    </div>

    <div class="terminal-box">
      <div class="term-bar" role="tablist" aria-label="Build target commands">
        <div class="term-tabs">
          {#each BUILD_TABS as tab}
            <button
              type="button"
              role="tab"
              aria-selected={activeTabId === tab.id}
              class="term-tab"
              class:active={activeTabId === tab.id}
              onclick={() => {
                activeTabId = tab.id;
                copied = false;
              }}
            >
              {tab.label}
            </button>
          {/each}
        </div>

        <button type="button" class="copy-cmd-btn" onclick={copyCommands}>
          <Icons name={copied ? 'check' : 'copy'} size={14} />
          <span>{copied ? 'Copied' : 'Copy commands'}</span>
        </button>
      </div>

      <p class="term-note">{currentTab.note}</p>
      <pre class="term-pre"><code>{currentTab.code}</code></pre>
    </div>

    <!-- Clean 2-column ruled license & repository band -->
    <div class="closing-grid">
      <div class="closing-col">
        <h3>Source-available under FSL-1.1-ALv2</h3>
        <p>
          Free to inspect, compile, modify, and use for personal, educational, research, and
          internal non-competing work. Competing commercial substitutes are not permitted, and each
          release automatically converts to Apache License 2.0 two years after publication.
        </p>
        <a
          href={PROJECT.licenseUrl}
          target="_blank"
          rel="noopener noreferrer"
          class="text-link"
        >
          Read full license on GitHub
        </a>
      </div>

      <div class="closing-col repo-col">
        <h3>Inspect the source repository</h3>
        <p>
          Browse the Go and Svelte 5 monorepo, check open issues, read the setup documentation, or
          clone TNotes directly from GitHub.
        </p>
        <div class="repo-actions">
          <a
            href={PROJECT.repoUrl}
            target="_blank"
            rel="noopener noreferrer"
            class="action-primary"
          >
            <Icons name="github" size={17} />
            <span>fmilleschitz/TNotes</span>
          </a>
          <a
            href={PROJECT.issuesUrl}
            target="_blank"
            rel="noopener noreferrer"
            class="action-secondary"
          >
            <span>Open an issue</span>
          </a>
        </div>
      </div>
    </div>
  </div>
</section>

<style>
  .start-head {
    margin-bottom: 32px;
  }

  .terminal-box {
    border-radius: 12px;
    overflow: hidden;
    background: #0f131c;
    color: #e2e8f0;
    border: 1px solid #283349;
    box-shadow: 0 22px 52px -24px rgba(0, 0, 0, 0.72);
    margin-bottom: 52px;
  }

  .term-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 14px;
    background: #141925;
    border-bottom: 1px solid #1e2536;
    flex-wrap: wrap;
  }

  .term-tabs {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
  }

  .term-tab {
    height: 32px;
    padding: 0 12px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: #94a3b8;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 0.14s ease, color 0.14s ease;
  }

  .term-tab:hover {
    color: #f8fafc;
  }

  .term-tab.active {
    background: var(--cobalt);
    color: var(--cobalt-ink);
    font-weight: 600;
  }

  .copy-cmd-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 32px;
    padding: 0 11px;
    border-radius: 6px;
    border: 1px solid #2b3650;
    background: #1b2231;
    color: #f8fafc;
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
    transition: border-color 0.15s ease;
  }

  .copy-cmd-btn:hover {
    border-color: #60a5fa;
  }

  .term-note {
    margin: 0;
    padding: 14px 20px 0 20px;
    font-size: 13.5px;
    color: #94a3b8;
  }

  .term-pre {
    margin: 0;
    padding: 16px 20px 22px 20px;
    font-family: var(--font-mono);
    font-size: 13px;
    line-height: 1.72;
    color: #f1f5f9;
    overflow-x: auto;
  }

  .closing-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    border-top: 1px solid var(--rule);
  }

  .closing-col {
    min-width: 0;
    padding: 32px 32px 8px 0;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .repo-col {
    padding: 32px 0 8px 32px;
    border-left: 1px solid var(--rule);
  }

  .closing-col h3 {
    margin: 0;
    font-size: 1.15rem;
    font-weight: 600;
    color: var(--ink);
  }

  .closing-col p {
    margin: 0;
    font-size: 14.5px;
    line-height: 1.62;
    color: var(--graphite);
    max-width: 52ch;
  }

  .text-link {
    align-self: flex-start;
    margin-top: 4px;
    font-size: 14px;
    font-weight: 500;
    color: var(--cobalt);
    text-decoration: underline;
    text-underline-offset: 3px;
  }

  .text-link:hover {
    color: var(--cobalt-hover);
  }

  .repo-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    margin-top: 4px;
  }

  @media (max-width: 820px) {
    .closing-grid {
      grid-template-columns: 1fr;
    }
    .closing-col,
    .repo-col {
      padding: 26px 0;
      border-left: none;
    }
    .repo-col {
      border-top: 1px solid var(--rule);
    }
  }
</style>
