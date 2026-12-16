<script lang="ts">
  import {
    ALL_FONT_NAMES,
    FONT_PRESETS,
    THEME_PRESETS,
    getTheme,
    themeStyleVars,
  } from '../data/themes';

  interface Props {
    activeThemeId: string;
    onSelectTheme: (id: string) => void;
  }

  let { activeThemeId, onSelectTheme }: Props = $props();

  let filterKind = $state<'all' | 'dark' | 'light'>('all');
  let activeFontId = $state('jetbrains-mono');
  let ligaturesOn = $state(true);

  let filteredThemes = $derived(
    filterKind === 'all'
      ? THEME_PRESETS
      : THEME_PRESETS.filter((t) => t.kind === filterKind)
  );

  let currentTheme = $derived(getTheme(activeThemeId));
  let currentFont = $derived(
    FONT_PRESETS.find((f) => f.id === activeFontId) ?? FONT_PRESETS[0]
  );
  let previewStyle = $derived(
    themeStyleVars(currentTheme, currentFont.family, ligaturesOn)
  );
</script>

<section id="themes" class="band">
  <div class="wrap">
    <div class="themes-head">
      <div>
        <h2 class="band-heading">14 color schemes and 10 offline fonts</h2>
        <p class="band-copy">
          Switch across 9 dark and 5 light themes across CodeMirror 6, Goldmark preview, Chroma
          syntax blocks, and side-by-side diffs without losing editor undo history. Picking a
          theme below also updates the live workspace above.
        </p>
      </div>

      <div class="filter-bar" role="group" aria-label="Filter themes by light or dark">
        <button
          type="button"
          class="filter-btn"
          class:active={filterKind === 'all'}
          onclick={() => (filterKind = 'all')}
        >
          All (14)
        </button>
        <button
          type="button"
          class="filter-btn"
          class:active={filterKind === 'dark'}
          onclick={() => (filterKind = 'dark')}
        >
          Dark (9)
        </button>
        <button
          type="button"
          class="filter-btn"
          class:active={filterKind === 'light'}
          onclick={() => (filterKind = 'light')}
        >
          Light (5)
        </button>
      </div>
    </div>

    <div class="studio-grid">
      <div class="swatch-grid">
        {#each filteredThemes as theme (theme.id)}
          <button
            type="button"
            class="swatch-item"
            class:active={activeThemeId === theme.id}
            onclick={() => onSelectTheme(theme.id)}
          >
            <div class="swatch-row">
              <span class="swatch-name">{theme.name}</span>
              <span class="swatch-kind">{theme.kind === 'dark' ? 'Dark' : 'Light'}</span>
            </div>
            <div class="palette-bar" aria-hidden="true">
              <span style={`background: ${theme.editor}`}></span>
              <span style={`background: ${theme.sidebar}`}></span>
              <span style={`background: ${theme.accent}`}></span>
              <span style={`background: ${theme.synKeyword}`}></span>
              <span style={`background: ${theme.synString}`}></span>
            </div>
          </button>
        {/each}
      </div>

      <div class="theme-specimen" style={previewStyle}>
        <div class="sp-top">
          <div>
            <strong>{currentTheme.name}</strong>
            <span class="sp-desc">{currentTheme.description}</span>
          </div>
          <span class="sp-kind">{currentTheme.kind === 'dark' ? 'Dark' : 'Light'}</span>
        </div>

        <div class="sp-body">
          <div class="sp-meta">
            <span>{currentFont.name}</span>
            <span>Ligatures: {ligaturesOn ? 'On' : 'Off'}</span>
          </div>

          <pre class="sp-pre"><code><span class="st-h1"># Zero-flash theme persistence</span>
<span class="st-comment">// Saved to settings.json (0600) with startup cache</span>
<span class="st-kw">export function</span> <span class="st-fn">applyAppearance</span>(cfg: <span class="st-type">ThemePreset</span>) &#123;
  <span class="st-kw">const</span> ready = cfg.latency &lt;= <span class="st-num">16</span> &amp;&amp; cfg.mode !== <span class="st-str">"flash"</span>;
  <span class="st-kw">return</span> ready =&gt; root.setProperty(<span class="st-str">"--accent"</span>, <span class="st-str">"{currentTheme.accent}"</span>);
&#125;</code></pre>
        </div>

        <div class="sp-fonts">
          <div class="fonts-head">
            <span>Preview bundled fonts</span>
            <button
              type="button"
              class="lig-btn"
              class:on={ligaturesOn}
              onclick={() => (ligaturesOn = !ligaturesOn)}
            >
              <span>Ligatures (=&gt; !== &lt;=)</span>
              <span class="lig-state">{ligaturesOn ? 'On' : 'Off'}</span>
            </button>
          </div>

          <div class="font-list">
            {#each FONT_PRESETS as font}
              <button
                type="button"
                class="font-chip"
                class:active={activeFontId === font.id}
                onclick={() => (activeFontId = font.id)}
              >
                {font.name}
              </button>
            {/each}
          </div>

          <p class="fonts-footnote">
            Includes {ALL_FONT_NAMES.join(', ')} with configurable size (12 to 22 px) and line
            height (1.4 to 2.0).
          </p>
        </div>
      </div>
    </div>
  </div>
</section>

<style>
  .themes-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 24px;
    flex-wrap: wrap;
    margin-bottom: 36px;
  }

  .filter-bar {
    display: inline-flex;
    padding: 3px;
    border-radius: 8px;
    background: var(--sheet-muted);
    border: 1px solid var(--rule);
  }

  .filter-btn {
    height: 32px;
    padding: 0 12px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--graphite);
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 0.14s ease, color 0.14s ease;
  }

  .filter-btn.active {
    background: var(--sheet);
    color: var(--ink);
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
  }

  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
    gap: 28px;
    align-items: start;
  }

  .swatch-grid {
    min-width: 0;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .swatch-item {
    min-width: 0;
    padding: 11px 12px;
    border-radius: 8px;
    border: 1px solid var(--rule);
    background: var(--sheet);
    text-align: left;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 8px;
    transition: border-color 0.15s ease, box-shadow 0.15s ease;
  }

  .swatch-item:hover {
    border-color: var(--rule-strong);
  }

  .swatch-item.active {
    border-color: var(--cobalt);
    box-shadow: 0 0 0 2px var(--cobalt-ring);
  }

  .swatch-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .swatch-name {
    font-size: 13.5px;
    font-weight: 500;
    color: var(--ink);
  }

  .swatch-kind {
    font-size: 11.5px;
    color: var(--slate-muted);
  }

  .palette-bar {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    gap: 4px;
    height: 10px;
  }

  .palette-bar span {
    border-radius: 3px;
    border: 1px solid rgba(255, 255, 255, 0.12);
  }

  /* Live specimen */
  .theme-specimen {
    min-width: 0;
    border-radius: 12px;
    overflow: hidden;
    background: var(--t-app);
    color: var(--t-text);
    border: 1px solid #2b354b;
    box-shadow: 0 24px 54px -22px rgba(0, 0, 0, 0.72);
    display: flex;
    flex-direction: column;
    transition: background-color 0.28s ease, color 0.28s ease;
  }

  .sp-top {
    padding: 16px 20px;
    background: var(--t-sidebar);
    border-bottom: 1px solid var(--t-border);
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .sp-top strong {
    display: block;
    font-size: 15px;
    color: var(--t-heading);
    margin-bottom: 2px;
  }

  .sp-desc {
    font-size: 12.5px;
    color: var(--t-secondary);
  }

  .sp-kind {
    font-size: 11.5px;
    font-weight: 500;
    padding: 2px 8px;
    border-radius: 5px;
    background: var(--t-accent-soft);
    color: var(--t-accent);
  }

  .sp-body {
    padding: 18px 20px;
    background: var(--t-editor);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .sp-meta {
    display: flex;
    justify-content: space-between;
    font-size: 12px;
    color: var(--t-muted);
  }

  .sp-pre {
    margin: 0;
    padding: 16px;
    border-radius: 8px;
    background: var(--t-code);
    border: 1px solid var(--t-border);
    font-family: var(--t-font-editor);
    font-feature-settings: var(--t-ligatures);
    font-size: 13px;
    line-height: 1.72;
    overflow-x: auto;
  }

  .st-h1 { color: var(--t-syn-h1); font-weight: 600; }
  .st-comment { color: var(--t-syn-comment); font-style: italic; }
  .st-kw { color: var(--t-syn-kw); }
  .st-fn { color: var(--t-syn-fn); }
  .st-type { color: var(--t-syn-type); }
  .st-num { color: var(--t-syn-num); }
  .st-str { color: var(--t-syn-str); }

  .sp-fonts {
    padding: 16px 20px 18px 20px;
    background: var(--t-panel);
    border-top: 1px solid var(--t-border);
    display: flex;
    flex-direction: column;
    gap: 11px;
  }

  .fonts-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    font-size: 12.5px;
    font-weight: 500;
    color: var(--t-heading);
  }

  .lig-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 4px 9px;
    border-radius: 6px;
    border: 1px solid var(--t-border-strong);
    background: var(--t-elevated);
    color: var(--t-secondary);
    font-family: var(--font-mono);
    font-size: 11px;
    cursor: pointer;
  }

  .lig-state {
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--t-hover);
    color: var(--t-muted);
  }

  .lig-btn.on .lig-state {
    background: var(--t-accent);
    color: var(--t-on-accent);
    font-weight: 600;
  }

  .font-list {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
  }

  .font-chip {
    padding: 5px 10px;
    border-radius: 6px;
    border: 1px solid var(--t-border);
    background: var(--t-input);
    color: var(--t-secondary);
    font-size: 12px;
    cursor: pointer;
  }

  .font-chip.active {
    border-color: var(--t-accent);
    background: var(--t-accent-soft);
    color: var(--t-accent);
    font-weight: 500;
  }

  .fonts-footnote {
    margin: 0;
    font-size: 12px;
    line-height: 1.5;
    color: var(--t-muted);
  }

  @media (max-width: 960px) {
    .studio-grid {
      grid-template-columns: 1fr;
    }
  }

  @media (max-width: 520px) {
    .swatch-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
