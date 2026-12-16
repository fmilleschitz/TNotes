<script lang="ts">
  import { KEYBOARD_SHORTCUTS, TECH_STACK_LAYERS } from '../data/content';

  let shortcutFilter = $state<'All' | 'Navigation' | 'Editing' | 'Panels' | 'Appearance'>('All');
  const categories: ('All' | 'Navigation' | 'Editing' | 'Panels' | 'Appearance')[] = [
    'All',
    'Navigation',
    'Panels',
    'Editing',
    'Appearance',
  ];

  let visibleShortcuts = $derived(
    shortcutFilter === 'All'
      ? KEYBOARD_SHORTCUTS
      : KEYBOARD_SHORTCUTS.filter((s) => s.category === shortcutFilter)
  );
</script>

<section id="architecture" class="band">
  <div class="wrap">
    <div class="arch-intro">
      <h2 class="band-heading">Pure Go core, Svelte 5 interface</h2>
      <p class="band-copy">
        A single Go backend talks to a Bun and Svelte 5 frontend over typed Wails v2 bindings. All
        document rendering sits behind a <code>DocumentEngine</code> interface, ready to plug in
        full <code>.tex</code> compilation (Tectonic) alongside Markdown.
      </p>
    </div>

    <!-- Clean Blueprint Schematic -->
    <div class="schematic">
      <div class="sch-box">
        <span class="sch-role">WebView2 / WebKit2GTK frontend</span>
        <h3>Bun, TypeScript, Svelte 5</h3>
        <p>CodeMirror 6, Lezer syntax grammars, @codemirror/merge diffs, bundled KaTeX, and 14 live themes.</p>
      </div>

      <div class="sch-bridge" aria-hidden="true">
        <div class="bridge-line">
          <span class="bridge-pulse"></span>
        </div>
        <span class="bridge-caption">Wails v2 IPC (~50 ms)</span>
      </div>

      <div class="sch-box">
        <span class="sch-role">Pure-Go backend (CGO_ENABLED=0)</span>
        <h3>Go 1.25+ core engine</h3>
        <p>Goldmark + Chroma v2, fsnotify file watcher, modernc.org/sqlite FTS5, local git CLI, Ed25519 licensing, and SHA-256 updater.</p>
      </div>
    </div>

    <!-- Clean Ruled Spec Table -->
    <div class="spec-table">
      {#each TECH_STACK_LAYERS as row}
        <div class="spec-row">
          <span class="spec-layer">{row.layer}</span>
          <strong class="spec-tech">{row.tech}</strong>
          <span class="spec-detail">{row.detail}</span>
        </div>
      {/each}
    </div>

    <!-- Keyboard Shortcuts Reference -->
    <div class="shortcuts-section">
      <div class="sc-head">
        <div>
          <h3>Keyboard shortcuts</h3>
          <p>Reach files, git panels, code notes, snippets, export, and appearance without leaving the keyboard.</p>
        </div>

        <div class="sc-tabs" role="group" aria-label="Filter keyboard shortcuts">
          {#each categories as cat}
            <button
              type="button"
              class="sc-tab"
              class:active={shortcutFilter === cat}
              onclick={() => (shortcutFilter = cat)}
            >
              {cat}
            </button>
          {/each}
        </div>
      </div>

      <div class="sc-table">
        {#each visibleShortcuts as sc}
          <div class="sc-row">
            <div class="sc-keys">
              {#each sc.keys as k, idx}
                {#if idx > 0}<span class="sc-plus">+</span>{/if}
                <span class="keycap">{k}</span>
              {/each}
            </div>
            <span class="sc-desc">{sc.action}</span>
          </div>
        {/each}
      </div>
    </div>
  </div>
</section>

<style>
  .arch-intro {
    margin-bottom: 40px;
  }

  .arch-intro code {
    font-family: var(--font-mono);
    font-size: 0.88em;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--sheet-muted);
    color: var(--ink);
  }

  .schematic {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 170px minmax(0, 1fr);
    align-items: center;
    gap: 16px;
    margin-bottom: 36px;
  }

  .sch-box {
    min-width: 0;
    padding: 22px 24px;
    border-radius: 10px;
    background: var(--sheet);
    border: 1px solid var(--rule);
  }

  .sch-role {
    display: block;
    font-size: 12.5px;
    font-weight: 500;
    color: var(--cobalt);
    margin-bottom: 6px;
  }

  .sch-box h3 {
    margin: 0 0 8px 0;
    font-size: 1.12rem;
    font-weight: 600;
    color: var(--ink);
  }

  .sch-box p {
    margin: 0;
    font-size: 14px;
    line-height: 1.58;
    color: var(--graphite);
  }

  .sch-bridge {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
  }

  .bridge-line {
    position: relative;
    width: 100%;
    height: 2px;
    background: var(--rule-strong);
    overflow: hidden;
    border-radius: 999px;
  }

  .bridge-pulse {
    position: absolute;
    top: 0;
    left: -35%;
    width: 35%;
    height: 100%;
    background: var(--cobalt);
    animation: ipcSweep 2.6s ease-in-out infinite;
  }

  @keyframes ipcSweep {
    0% { left: -35%; }
    100% { left: 100%; }
  }

  .bridge-caption {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--slate-muted);
    white-space: nowrap;
  }

  /* Tech Stack Ruled Table */
  .spec-table {
    border-top: 1px solid var(--rule);
    margin-bottom: 64px;
  }

  .spec-row {
    display: grid;
    grid-template-columns: 180px 260px minmax(0, 1fr);
    gap: 18px;
    align-items: baseline;
    padding: 13px 0;
    border-bottom: 1px solid var(--rule);
    font-size: 14.5px;
  }

  .spec-layer {
    color: var(--slate-muted);
  }

  .spec-tech {
    font-weight: 600;
    color: var(--ink);
  }

  .spec-detail {
    color: var(--graphite);
  }

  /* Keyboard Shortcuts */
  .sc-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 20px;
    flex-wrap: wrap;
    margin-bottom: 20px;
  }

  .sc-head h3 {
    margin: 0 0 4px 0;
    font-size: 1.25rem;
    font-weight: 600;
    color: var(--ink);
  }

  .sc-head p {
    margin: 0;
    font-size: 14.5px;
    color: var(--graphite);
  }

  .sc-tabs {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 4px;
    padding: 3px;
    border-radius: 8px;
    background: var(--sheet-muted);
    border: 1px solid var(--rule);
  }

  .sc-tab {
    height: 30px;
    padding: 0 10px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--graphite);
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
  }

  .sc-tab.active {
    background: var(--sheet);
    color: var(--ink);
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
  }

  .sc-table {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    column-gap: 36px;
    border-top: 1px solid var(--rule);
  }

  .sc-row {
    display: grid;
    grid-template-columns: 152px minmax(0, 1fr);
    align-items: center;
    gap: 14px;
    padding: 12px 0;
    border-bottom: 1px solid var(--rule);
  }

  .sc-keys {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  .sc-plus {
    font-size: 11px;
    color: var(--slate-muted);
  }

  .sc-desc {
    font-size: 13.5px;
    color: var(--graphite);
    text-align: left;
  }

  @media (max-width: 960px) {
    .schematic {
      grid-template-columns: 1fr;
    }
    .spec-row {
      grid-template-columns: 1fr;
      gap: 4px;
    }
    .sc-table {
      grid-template-columns: 1fr;
    }
  }

  @media (max-width: 560px) {
    .sc-row {
      grid-template-columns: 1fr;
      gap: 6px;
    }
  }
</style>
