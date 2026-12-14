<script lang="ts">
  import type { BrowserStatus, HTMLOptions, PDFOptions, TeamConfig } from '../lib/types';

  interface Props {
    open: boolean;
    initialFormat: 'html' | 'pdf';
    defaultFileName: string;
    defaultTitle: string;
    browserStatus: BrowserStatus | null;
    teamConfig: TeamConfig | null;
    onDetectBrowser: (override: string) => Promise<BrowserStatus>;
    onExportHTML: (opts: HTMLOptions) => Promise<void>;
    onExportPDF: (opts: PDFOptions) => Promise<void>;
    onClose: () => void;
  }

  let {
    open,
    initialFormat,
    defaultFileName,
    defaultTitle,
    browserStatus,
    teamConfig,
    onDetectBrowser,
    onExportHTML,
    onExportPDF,
    onClose,
  }: Props = $props();

  let format = $state<'html' | 'pdf'>('html');
  let title = $state('');
  let subtitle = $state('');
  let author = $state('');
  let theme = $state<'light' | 'dark'>('light');
  let includeMath = $state(true);
  let includeToc = $state(true);
  let includeCover = $state(true);
  let pageSize = $state<'A4' | 'Letter'>('A4');
  let browserOverride = $state('');
  let localBrowser = $state<BrowserStatus | null>(null);
  let exporting = $state(false);
  let errorMsg = $state('');

  $effect(() => {
    if (open) {
      format = initialFormat;
      title = defaultTitle;
      errorMsg = '';
      localBrowser = browserStatus;
      if (teamConfig?.initialized) {
        if (!author && teamConfig.export.author) author = teamConfig.export.author;
        theme = teamConfig.export.theme === 'dark' ? 'dark' : 'light';
        pageSize = teamConfig.export.pageSize === 'Letter' ? 'Letter' : 'A4';
        includeCover = teamConfig.export.includeCover;
        includeToc = teamConfig.export.includeToc;
        includeMath = teamConfig.export.includeMath;
      }
      if (!localBrowser) {
        void onDetectBrowser(browserOverride).then((st) => {
          localBrowser = st;
        });
      }
    }
  });

  async function recheckBrowser() {
    localBrowser = await onDetectBrowser(browserOverride);
  }

  $effect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  async function handleExport(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = '';
    exporting = true;
    try {
      if (format === 'html') {
        await onExportHTML({
          title: title.trim(),
          subtitle: subtitle.trim(),
          author: author.trim(),
          theme,
          includeMath,
          includeToc,
        });
      } else {
        await onExportPDF({
          title: title.trim(),
          subtitle: subtitle.trim(),
          author: author.trim(),
          includeCover,
          includeToc,
          includeMath,
          pageSize,
          browserOverride: browserOverride.trim(),
        });
      }
      onClose();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      exporting = false;
    }
  }
</script>

{#if open}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="backdrop" onclick={onClose}>
    <div
      class="modal"
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      aria-label="Export Document"
      tabindex="-1"
    >
      <div class="modal-header">
        <div>
          <h2>Export Document</h2>
          <p class="subtitle">Source: <code>{defaultFileName}</code></p>
        </div>
        <button type="button" class="close-btn" onclick={onClose} aria-label="Close">×</button>
      </div>

      <div class="format-tabs">
        <button type="button" class:active={format === 'html'} onclick={() => (format = 'html')}>
          Standalone HTML
        </button>
        <button type="button" class:active={format === 'pdf'} onclick={() => (format = 'pdf')}>
          PDF (Headless Edge / Chromium)
        </button>
      </div>

      <form class="form" onsubmit={handleExport}>
        {#if errorMsg}
          <div class="error-box">{errorMsg}</div>
        {/if}

        <label class="field">
          <span>Document Title</span>
          <input bind:value={title} placeholder="Auto-detected from H1 heading" />
        </label>

        <div class="row-2">
          <label class="field">
            <span>Subtitle <small>(optional)</small></span>
            <input bind:value={subtitle} placeholder="Architecture Reference" />
          </label>
          <label class="field">
            <span>Author <small>(optional)</small></span>
            <input bind:value={author} placeholder="Engineering Team" />
          </label>
        </div>

        {#if format === 'html'}
          <label class="field">
            <span>Theme</span>
            <select bind:value={theme}>
              <option value="light">Light (Print-friendly)</option>
              <option value="dark">Dark (TNotes Editor)</option>
            </select>
          </label>
        {:else}
          <label class="field">
            <span>Page Size</span>
            <select bind:value={pageSize}>
              <option value="A4">A4 (210 × 297 mm)</option>
              <option value="Letter">US Letter</option>
            </select>
          </label>
        {/if}

        <div class="toggles">
          {#if format === 'pdf'}
            <label class="toggle">
              <input type="checkbox" bind:checked={includeCover} />
              <span>Include Cover Page (Title, Author, Date)</span>
            </label>
          {/if}
          <label class="toggle">
            <input type="checkbox" bind:checked={includeToc} />
            <span>Include Table of Contents (H1–H3)</span>
          </label>
          <label class="toggle">
            <input type="checkbox" bind:checked={includeMath} />
            <span>Embed Offline KaTeX Math CSS &amp; Fonts</span>
          </label>
        </div>

        {#if format === 'pdf'}
          <div class="browser-box">
            <div class="browser-status">
              {#if localBrowser?.found}
                <span class="ok">✓ Browser ready:</span>
                <code>{localBrowser.name}</code>
              {:else}
                <span class="warn">⚠ No headless Edge/Chrome detected automatically.</span>
              {/if}
            </div>
            <div class="browser-override-row">
              <input
                bind:value={browserOverride}
                placeholder="Optional custom path to msedge / chrome executable"
                class="mono"
              />
              <button type="button" class="btn small" onclick={() => void recheckBrowser()}>
                Check
              </button>
            </div>
          </div>
        {/if}

        {#if teamConfig?.initialized && teamConfig.export.customCss}
          <div class="team-css-note">
            Using team template CSS: <code>.doceditor/templates/{teamConfig.export.customCss}</code>
          </div>
        {/if}

        <div class="modal-footer">
          <button type="button" class="btn" onclick={onClose}>Cancel</button>
          <button
            type="submit"
            class="btn primary"
            disabled={exporting || (format === 'pdf' && !localBrowser?.found && !browserOverride.trim())}
          >
            {exporting ? 'Exporting...' : format === 'html' ? 'Export Standalone HTML...' : 'Export PDF...'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: var(--backdrop-bg);
    backdrop-filter: blur(4px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    width: min(550px, 92vw);
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 14px;
    box-shadow: var(--shadow-modal);
    overflow: hidden;
  }

  .modal-header {
    padding: 16px 18px 12px 18px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    border-bottom: 1px solid var(--border-subtle);
  }

  .modal-header h2 {
    margin: 0 0 3px 0;
    font-size: 16px;
    color: var(--text-primary);
  }

  .subtitle {
    margin: 0;
    font-size: 12px;
    color: var(--text-muted);
  }

  .subtitle code {
    font-family: var(--font-mono);
    color: var(--accent);
  }

  .close-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    font-size: 20px;
    line-height: 1;
    cursor: pointer;
  }

  .close-btn:hover {
    color: var(--text-primary);
  }

  .format-tabs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border-subtle);
  }

  .format-tabs button {
    background: transparent;
    border: none;
    border-bottom: 2px solid transparent;
    padding: 10px 12px;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-muted);
    cursor: pointer;
  }

  .format-tabs button.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
    background: rgba(56, 189, 248, 0.06);
  }

  .form {
    padding: 16px 18px 18px 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .error-box {
    padding: 8px 10px;
    border-radius: 6px;
    background: rgba(248, 113, 113, 0.14);
    border: 1px solid rgba(248, 113, 113, 0.4);
    color: var(--danger);
    font-size: 12px;
    line-height: 1.4;
  }

  .row-2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 11.5px;
    color: var(--text-secondary);
  }

  .field input,
  .field select {
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    padding: 7px 10px;
    font-size: 12.5px;
    color: var(--text-primary);
  }

  .field input:focus,
  .field select:focus {
    border-color: var(--accent);
  }

  .toggles {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 10px 12px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12.5px;
    color: var(--text-primary);
    cursor: pointer;
  }

  .browser-box {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px 12px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
  }

  .browser-status {
    font-size: 12px;
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .browser-status .ok {
    color: var(--success);
    font-weight: 600;
  }

  .browser-status .warn {
    color: var(--dirty);
  }

  .browser-status code {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text-secondary);
  }

  .browser-override-row {
    display: flex;
    gap: 6px;
  }

  .browser-override-row input {
    flex: 1;
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    padding: 5px 8px;
    font-size: 11.5px;
    outline: none;
  }

  .mono {
    font-family: var(--font-mono);
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  .btn {
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 7px 14px;
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
  }

  .btn.small {
    padding: 5px 10px;
    font-size: 11.5px;
  }

  .btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--text-on-accent);
    font-weight: 600;
  }

  .btn.primary:hover:not(:disabled) {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .team-css-note {
    font-size: 11.5px;
    color: var(--success);
    background: var(--success-soft);
    border: 1px solid var(--success);
    border-radius: 7px;
    padding: 7px 10px;
  }

  .team-css-note code {
    font-family: var(--font-mono);
    font-size: 11px;
  }
</style>
