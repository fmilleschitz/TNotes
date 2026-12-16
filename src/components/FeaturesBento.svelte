<script lang="ts">
  import katex from 'katex';
  import { onVisible } from '../lib/actions';

  let barsRevealed = $state(false);
  let activeStop = $state(0);

  const tabStops = [
    { token: '$1', hint: 'Jump 1: document number' },
    { token: '${2:Accepted}', hint: 'Jump 2: default status' },
    { token: '$0', hint: 'Jump 3: final cursor position' },
  ];

  const formulaHtml = katex.renderToString(
    '\\nabla \\cdot \\mathbf{E} = \\frac{\\rho}{\\varepsilon_0} \\;\\Longrightarrow\\; \\oint \\mathbf{E} \\cdot d\\mathbf{A} = \\frac{Q}{\\varepsilon_0}',
    { displayMode: false, throwOnError: false }
  );

  function stepTabStop() {
    activeStop = (activeStop + 1) % tabStops.length;
  }
</script>

<section id="features" class="band">
  <div class="wrap capabilities-layout">
    <div class="cap-intro">
      <h2 class="band-heading">Built for focused technical writing</h2>
      <p class="band-copy">
        Every subsystem is chosen to keep TNotes fast, self-contained, and maintainable without a
        C toolchain or cloud backend.
      </p>
    </div>

    <!-- Ruled editorial specification grid (no identical SaaS card kit) -->
    <div class="cap-matrix">
      <div class="cap-row">
        <article class="cap-cell">
          <h3>Write Markdown and LaTeX side by side</h3>
          <p>
            Go renders Markdown through Goldmark (~50 ms debounce) with GFM tables, footnotes,
            task lists, and Chroma syntax highlighting across 12 languages. Inline
            <code>$...$</code> and display <code>$$...$$</code> formulas render offline via
            bundled KaTeX, while injected <code>data-line</code> markers keep scrolling locked in
            both directions. Raw unsafe HTML stays off by default.
          </p>
          <div class="specimen-inline math-specimen">
            {@html formulaHtml}
          </div>
        </article>

        <article class="cap-cell" use:onVisible={() => (barsRevealed = true)}>
          <h3>Native ~11 MB installer, zero CGO</h3>
          <p>
            Instead of shipping Chromium inside every app, TNotes uses Windows Edge WebView2 and
            Linux WebKit2GTK via Wails v2. Pure-Go dependencies mean Windows builds run with
            <code>CGO_ENABLED=0</code> and launch without Electron's memory overhead.
          </p>
          <div class="footprint-chart" aria-label="Installer footprint comparison">
            <div class="fp-row">
              <div class="fp-meta"><span>TNotes Windows installer</span><strong>11 MB</strong></div>
              <div class="fp-track">
                <div class="fp-bar primary" style={`width: ${barsRevealed ? '8%' : '0%'}`}></div>
              </div>
            </div>
            <div class="fp-row">
              <div class="fp-meta"><span>TNotes standalone binary</span><strong>23 MB</strong></div>
              <div class="fp-track">
                <div class="fp-bar secondary" style={`width: ${barsRevealed ? '16%' : '0%'}`}></div>
              </div>
            </div>
            <div class="fp-row">
              <div class="fp-meta"><span class="muted">Typical Electron editor</span><span class="muted">165 MB</span></div>
              <div class="fp-track">
                <div class="fp-bar baseline" style={`width: ${barsRevealed ? '100%' : '0%'}`}></div>
              </div>
            </div>
          </div>
        </article>
      </div>

      <div class="cap-row">
        <article class="cap-cell">
          <h3>YAML and Markdown snippets with Tab-stops</h3>
          <p>
            Keep reusable templates in your personal folder or share them inside
            <code>.doceditor/snippets/</code>. Type a trigger like <code>!adr</code>,
            <code>!http</code>, or <code>!math</code> and step through placeholders using
            CodeMirror 6's native Tab-stop engine.
          </p>
          <div class="specimen-inline tabstop-box">
            <div class="ts-code">
              <span class="ts-muted"># </span>
              <span class="ts-slot" class:active={activeStop === 0}>ADR-042</span>
              <span class="ts-muted"> status: </span>
              <span class="ts-slot" class:active={activeStop === 1}>Accepted</span>
              <span class="ts-caret" class:active={activeStop === 2}>|</span>
            </div>
            <div class="ts-bar">
              <span class="ts-hint">{tabStops[activeStop].hint}</span>
              <button type="button" class="ts-step-btn" onclick={stepTabStop}>
                Press Tab
              </button>
            </div>
          </div>
        </article>

        <article class="cap-cell">
          <h3>Instant SQLite FTS5 code notes</h3>
          <p>
            Press <code>Ctrl+Shift+N</code> to search saved snippets, queries, and reference blocks
            backed by pure-Go SQLite FTS5 (<code>modernc.org/sqlite</code>). Results rank with
            BM25 and filter cleanly by tag, language, or pin status, ready for one-click copy or
            fenced Markdown insertion.
          </p>
          <div class="spec-facts">
            <span>BM25 ranked full-text search</span>
            <span>Clickable tag and language filters</span>
            <span>Zero CGO SQLite driver</span>
          </div>
        </article>
      </div>

      <div class="cap-row">
        <article class="cap-cell">
          <h3>Offline HTML and print-ready PDF export</h3>
          <p>
            Export a single self-contained <code>.html</code> file with embedded light or dark
            styles, Chroma highlighting, optional Table of Contents, and Base64-embedded KaTeX
            fonts when math is present — or generate paginated A4/Letter PDFs with cover pages and
            <code>Page X / Y</code> running headers via headless Edge or Chromium.
          </p>
        </article>

        <article class="cap-cell">
          <h3>Offline Ed25519 licensing and SHA-256 updates</h3>
          <p>
            For team rollouts, TNotes verifies signed <code>.tnotes-license</code> files completely
            offline using an embedded Ed25519 public key — no phone-home checks. A standalone Go
            and PostgreSQL portal manages seats transactionally, and the built-in updater verifies
            release downloads with constant-time SHA-256 checks.
          </p>
        </article>
      </div>
    </div>
  </div>
</section>

<style>
  .capabilities-layout {
    display: grid;
    grid-template-columns: 290px minmax(0, 1fr);
    gap: 56px;
    align-items: start;
  }

  .cap-intro {
    position: sticky;
    top: 92px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .cap-matrix {
    min-width: 0;
    border-top: 1px solid var(--rule);
  }

  .cap-row {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    border-bottom: 1px solid var(--rule);
  }

  .cap-cell {
    min-width: 0;
    padding: 32px 28px 32px 0;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .cap-cell:nth-child(2) {
    padding: 32px 0 32px 28px;
    border-left: 1px solid var(--rule);
  }

  .cap-cell h3 {
    margin: 0;
    font-size: 1.12rem;
    font-weight: 600;
    letter-spacing: -0.02em;
    color: var(--ink);
  }

  .cap-cell p {
    margin: 0;
    font-size: 14.5px;
    line-height: 1.64;
    color: var(--graphite);
  }

  .cap-cell p code {
    font-family: var(--font-mono);
    font-size: 0.87em;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--sheet-muted);
    color: var(--ink);
  }

  .specimen-inline {
    margin-top: auto;
    padding: 14px 16px;
    border-radius: 8px;
    background: var(--sheet);
    border: 1px solid var(--rule);
  }

  .math-specimen {
    overflow-x: auto;
    text-align: center;
    color: var(--ink);
    font-size: 13.5px;
  }

  /* Footprint bars */
  .footprint-chart {
    margin-top: auto;
    display: flex;
    flex-direction: column;
    gap: 11px;
    padding-top: 6px;
  }

  .fp-row {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .fp-meta {
    display: flex;
    justify-content: space-between;
    font-size: 13px;
    color: var(--ink);
  }

  .fp-meta strong {
    font-family: var(--font-mono);
    font-size: 12.5px;
    font-weight: 600;
    color: var(--cobalt);
  }

  .fp-meta .muted {
    color: var(--slate-muted);
  }

  .fp-track {
    height: 7px;
    border-radius: 999px;
    background: var(--sheet-muted);
    overflow: hidden;
  }

  .fp-bar {
    height: 100%;
    border-radius: 999px;
    transition: width 0.85s var(--ease-standard);
  }

  .fp-bar.primary {
    background: var(--cobalt);
  }

  .fp-bar.secondary {
    background: #60a5fa;
  }

  .fp-bar.baseline {
    background: #334155;
  }

  /* Interactive Tab-Stop specimen */
  .tabstop-box {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .ts-code {
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: var(--ink);
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 3px;
  }

  .ts-muted {
    color: var(--slate-muted);
  }

  .ts-slot {
    padding: 1px 6px;
    border-radius: 4px;
    border: 1px dashed var(--rule-strong);
    transition: background-color 0.16s ease, border-color 0.16s ease, color 0.16s ease;
  }

  .ts-slot.active {
    background: var(--cobalt-tint);
    border-color: var(--cobalt);
    color: var(--cobalt);
    font-weight: 500;
  }

  .ts-caret {
    color: transparent;
    font-weight: 700;
  }

  .ts-caret.active {
    color: var(--cobalt);
  }

  .ts-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-top: 8px;
    border-top: 1px solid var(--rule);
  }

  .ts-hint {
    font-size: 12px;
    color: var(--slate-muted);
  }

  .ts-step-btn {
    padding: 4px 10px;
    border-radius: 6px;
    border: 1px solid var(--rule-strong);
    background: var(--canvas);
    color: var(--ink);
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    transition: border-color 0.15s ease, background-color 0.15s ease;
  }

  .ts-step-btn:hover {
    border-color: var(--cobalt);
    background: var(--cobalt-tint);
    color: var(--cobalt);
  }

  .spec-facts {
    margin-top: auto;
    padding-top: 8px;
    display: flex;
    flex-direction: column;
    gap: 5px;
    font-size: 13px;
    color: var(--slate-muted);
  }

  .spec-facts span::before {
    content: '— ';
    color: var(--cobalt);
  }

  @media (max-width: 1024px) {
    .capabilities-layout {
      grid-template-columns: 1fr;
      gap: 32px;
    }
    .cap-intro {
      position: static;
    }
  }

  @media (max-width: 720px) {
    .cap-row {
      grid-template-columns: 1fr;
    }
    .cap-cell,
    .cap-cell:nth-child(2) {
      padding: 26px 0;
      border-left: none;
    }
    .cap-cell:nth-child(2) {
      border-top: 1px solid var(--rule);
    }
  }
</style>
