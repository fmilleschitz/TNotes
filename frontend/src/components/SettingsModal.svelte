<script lang="ts">
  import {
    FONT_PRESETS,
    THEME_PRESETS,
    getFontPreset,
    getThemePreset,
    type AppearanceSettings,
  } from '../lib/appearance';
  import type {
    AppVersionInfo,
    LicenseStatus,
    UpdateCheckResult,
    UpdateDownloadResult,
  } from '../lib/types';
  import Icon from './Icon.svelte';

  interface Props {
    open: boolean;
    initialTab: 'appearance' | 'license' | 'updates';
    appearance: AppearanceSettings;
    licenseStatus: LicenseStatus;
    appVersion: AppVersionInfo;
    onUpdateAppearance: (patch: Partial<AppearanceSettings>) => Promise<void>;
    onResetAppearance: () => Promise<void>;
    onImportLicenseFile: () => Promise<void>;
    onInstallLicenseText: (raw: string) => Promise<void>;
    onRemoveLicense: () => Promise<void>;
    onCheckUpdates: (manifestUrl: string) => Promise<UpdateCheckResult>;
    onDownloadUpdate: (manifestUrl: string) => Promise<UpdateDownloadResult>;
    onLaunchUpdate: (filePath: string) => Promise<void>;
    onClose: () => void;
  }

  let {
    open,
    initialTab,
    appearance,
    licenseStatus,
    appVersion,
    onUpdateAppearance,
    onResetAppearance,
    onImportLicenseFile,
    onInstallLicenseText,
    onRemoveLicense,
    onCheckUpdates,
    onDownloadUpdate,
    onLaunchUpdate,
    onClose,
  }: Props = $props();

  let activeTab = $state<'appearance' | 'license' | 'updates'>('appearance');
  let themeFilter = $state<'all' | 'dark' | 'light'>('all');

  let showPasteBox = $state(false);
  let licenseText = $state('');
  let licenseError = $state('');
  let licenseBusy = $state(false);

  let manifestUrl = $state('');
  let updateResult = $state<UpdateCheckResult | null>(null);
  let downloadResult = $state<UpdateDownloadResult | null>(null);
  let updateError = $state('');
  let updateBusy = $state(false);

  let filteredThemes = $derived(
    themeFilter === 'all' ? THEME_PRESETS : THEME_PRESETS.filter((t) => t.kind === themeFilter)
  );
  let darkCount = $derived(THEME_PRESETS.filter((t) => t.kind === 'dark').length);
  let lightCount = $derived(THEME_PRESETS.filter((t) => t.kind === 'light').length);

  let monoFonts = $derived(FONT_PRESETS.filter((f) => f.category === 'mono'));
  let proseFonts = $derived(FONT_PRESETS.filter((f) => f.category !== 'mono'));
  let activeTheme = $derived(getThemePreset(appearance.themeId));
  let activeEditorFont = $derived(getFontPreset(appearance.editorFont));

  $effect(() => {
    if (open) {
      activeTab = initialTab;
      licenseError = '';
      updateError = '';
      if (!manifestUrl && appVersion.defaultManifestUrl) {
        manifestUrl = appVersion.defaultManifestUrl;
      }
    }
  });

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

  async function handleImportFile() {
    licenseError = '';
    licenseBusy = true;
    try {
      await onImportLicenseFile();
    } catch (err) {
      licenseError = err instanceof Error ? err.message : String(err);
    } finally {
      licenseBusy = false;
    }
  }

  async function handleInstallText(e: SubmitEvent) {
    e.preventDefault();
    if (!licenseText.trim()) return;
    licenseError = '';
    licenseBusy = true;
    try {
      await onInstallLicenseText(licenseText);
      licenseText = '';
      showPasteBox = false;
    } catch (err) {
      licenseError = err instanceof Error ? err.message : String(err);
    } finally {
      licenseBusy = false;
    }
  }

  async function handleCheckUpdates(e: SubmitEvent) {
    e.preventDefault();
    updateError = '';
    downloadResult = null;
    updateBusy = true;
    try {
      updateResult = await onCheckUpdates(manifestUrl.trim());
    } catch (err) {
      updateError = err instanceof Error ? err.message : String(err);
    } finally {
      updateBusy = false;
    }
  }

  async function handleLaunch() {
    if (!downloadResult) return;
    updateError = '';
    try {
      await onLaunchUpdate(downloadResult.filePath);
    } catch (err) {
      updateError = err instanceof Error ? err.message : String(err);
    }
  }

  async function handleDownload() {
    updateError = '';
    updateBusy = true;
    try {
      downloadResult = await onDownloadUpdate(manifestUrl.trim());
    } catch (err) {
      updateError = err instanceof Error ? err.message : String(err);
    } finally {
      updateBusy = false;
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
      aria-label="Settings, Appearance and License"
      tabindex="-1"
    >
      <div class="modal-header">
        <div>
          <h2>Preferences &amp; Settings</h2>
          <p class="subtitle">
            TNotes <code>v{appVersion.version}</code> · <code>{activeTheme.name}</code> · <code>{activeEditorFont.name}</code>
          </p>
        </div>
        <button type="button" class="close-btn" onclick={onClose} aria-label="Close">
          <Icon name="x" size={16} />
        </button>
      </div>

      <div class="tabs">
        <button
          type="button"
          class:active={activeTab === 'appearance'}
          onclick={() => (activeTab = 'appearance')}
        >
          <Icon name="palette" size={14} />
          <span>Appearance &amp; Fonts</span>
        </button>
        <button
          type="button"
          class:active={activeTab === 'license'}
          onclick={() => (activeTab = 'license')}
        >
          <Icon name="shield" size={14} />
          <span>Enterprise License</span>
        </button>
        <button
          type="button"
          class:active={activeTab === 'updates'}
          onclick={() => (activeTab = 'updates')}
        >
          <Icon name="refresh" size={14} />
          <span>Updates</span>
        </button>
      </div>

      <div class="body">
        {#if activeTab === 'appearance'}
          <!-- Color Scheme Section -->
          <section class="pref-section">
            <div class="section-head">
              <div>
                <h3>Color Scheme</h3>
                <p class="section-desc">Curated dark &amp; light palettes applied across editor, preview, and UI.</p>
              </div>
              <div class="segmented">
                <button type="button" class:active={themeFilter === 'all'} onclick={() => (themeFilter = 'all')}>
                  All ({THEME_PRESETS.length})
                </button>
                <button type="button" class:active={themeFilter === 'dark'} onclick={() => (themeFilter = 'dark')}>
                  <Icon name="moon" size={12} /> Dark ({darkCount})
                </button>
                <button type="button" class:active={themeFilter === 'light'} onclick={() => (themeFilter = 'light')}>
                  <Icon name="sun" size={12} /> Light ({lightCount})
                </button>
              </div>
            </div>

            <div class="theme-grid">
              {#each filteredThemes as theme (theme.id)}
                {@const selected = appearance.themeId === theme.id}
                <button
                  type="button"
                  class="theme-card"
                  class:selected
                  onclick={() => void onUpdateAppearance({ themeId: theme.id })}
                >
                  <div class="theme-preview" style={`background: ${theme.swatches[0]}; border-color: ${theme.vars['--border-subtle']}`}>
                    <div class="tp-sidebar" style={`background: ${theme.swatches[1]}; border-color: ${theme.vars['--border-subtle']}`}>
                      <span class="tp-dot" style={`background: ${theme.swatches[2]}`}></span>
                      <span class="tp-bar" style={`background: ${theme.vars['--text-muted']}`}></span>
                      <span class="tp-bar short" style={`background: ${theme.vars['--text-muted']}`}></span>
                    </div>
                    <div class="tp-editor">
                      <span class="tp-line" style={`width: 58%; background: ${theme.swatches[2]}`}></span>
                      <span class="tp-line" style={`width: 82%; background: ${theme.swatches[3]}`}></span>
                      <span class="tp-line" style={`width: 68%; background: ${theme.swatches[4]}`}></span>
                      <span class="tp-line" style={`width: 45%; background: ${theme.vars['--text-secondary']}`}></span>
                    </div>
                  </div>
                  <div class="theme-meta">
                    <span class="theme-name">{theme.name}</span>
                    {#if selected}
                      <span class="selected-badge"><Icon name="check" size={11} strokeWidth={2.5} /></span>
                    {:else}
                      <span class="kind-pill">{theme.kind}</span>
                    {/if}
                  </div>
                </button>
              {/each}
            </div>
          </section>

          <!-- Editor Typography Section -->
          <section class="pref-section">
            <div class="section-head">
              <div>
                <h3>Editor Font</h3>
                <p class="section-desc">Choose a crisp coding monospace or calm editorial prose font.</p>
              </div>
              <button type="button" class="btn subtle" onclick={() => void onResetAppearance()}>
                Reset Defaults
              </button>
            </div>

            <div class="font-group-label">Monospace (Code &amp; Technical Markdown)</div>
            <div class="font-grid">
              {#each monoFonts as font (font.id)}
                {@const selected = appearance.editorFont === font.id}
                <button
                  type="button"
                  class="font-card"
                  class:selected
                  onclick={() => void onUpdateAppearance({ editorFont: font.id })}
                >
                  <div class="font-top">
                    <span class="font-name">{font.name}</span>
                    {#if selected}
                      <span class="selected-badge"><Icon name="check" size={11} strokeWidth={2.5} /></span>
                    {:else if font.bundled}
                      <span class="kind-pill">Offline</span>
                    {/if}
                  </div>
                  <div class="font-sample" style={`font-family: ${font.family}`}>
                    func doc(a != b) =&gt; "äöüß"
                  </div>
                </button>
              {/each}
            </div>

            <div class="font-group-label" style="margin-top: 10px;">Proportional (Distraction-Free Writing)</div>
            <div class="font-grid">
              {#each proseFonts as font (font.id)}
                {@const selected = appearance.editorFont === font.id}
                <button
                  type="button"
                  class="font-card"
                  class:selected
                  onclick={() => void onUpdateAppearance({ editorFont: font.id })}
                >
                  <div class="font-top">
                    <span class="font-name">{font.name}</span>
                    {#if selected}
                      <span class="selected-badge"><Icon name="check" size={11} strokeWidth={2.5} /></span>
                    {:else if font.bundled}
                      <span class="kind-pill">Offline</span>
                    {/if}
                  </div>
                  <div class="font-sample" style={`font-family: ${font.family}`}>
                    Clear documentation — äöüß 0123
                  </div>
                </button>
              {/each}
            </div>

            <!-- Size, Line Height, Preview Font, Ligatures -->
            <div class="controls-grid">
              <div class="control-card">
                <div class="control-label">
                  <span>Font Size</span>
                  <strong class="mono">{appearance.editorFontSize}px</strong>
                </div>
                <div class="slider-row">
                  <button
                    type="button"
                    class="step-btn"
                    onclick={() =>
                      void onUpdateAppearance({
                        editorFontSize: Math.max(12, appearance.editorFontSize - 1),
                      })}
                  >
                    −
                  </button>
                  <input
                    type="range"
                    min="12"
                    max="22"
                    step="1"
                    value={appearance.editorFontSize}
                    oninput={(e) =>
                      void onUpdateAppearance({
                        editorFontSize: Number((e.currentTarget as HTMLInputElement).value),
                      })}
                  />
                  <button
                    type="button"
                    class="step-btn"
                    onclick={() =>
                      void onUpdateAppearance({
                        editorFontSize: Math.min(22, appearance.editorFontSize + 1),
                      })}
                  >
                    +
                  </button>
                </div>
              </div>

              <div class="control-card">
                <div class="control-label">
                  <span>Line Height</span>
                  <strong class="mono">{appearance.editorLineHeight.toFixed(1)}</strong>
                </div>
                <div class="segmented full">
                  {#each [{ v: 1.5, l: 'Compact' }, { v: 1.7, l: 'Calm' }, { v: 1.9, l: 'Airy' }] as opt (opt.v)}
                    <button
                      type="button"
                      class:active={Math.abs(appearance.editorLineHeight - opt.v) < 0.08}
                      onclick={() => void onUpdateAppearance({ editorLineHeight: opt.v })}
                    >
                      {opt.l}
                    </button>
                  {/each}
                </div>
              </div>

              <div class="control-card">
                <div class="control-label">
                  <span>Live Preview Font</span>
                </div>
                <select
                  class="clean-select"
                  value={appearance.previewFont}
                  onchange={(e) =>
                    void onUpdateAppearance({
                      previewFont: (e.currentTarget as HTMLSelectElement).value,
                    })}
                >
                  {#each FONT_PRESETS as f (f.id)}
                    <option value={f.id}>{f.name} ({f.category})</option>
                  {/each}
                </select>
              </div>

              <div class="control-card">
                <div class="control-label">
                  <span>Programming Ligatures</span>
                </div>
                <label class="switch-row">
                  <input
                    type="checkbox"
                    checked={appearance.fontLigatures}
                    onchange={(e) =>
                      void onUpdateAppearance({
                        fontLigatures: (e.currentTarget as HTMLInputElement).checked,
                      })}
                  />
                  <span>Enable <code>=&gt;</code> <code>!=</code> <code>-&gt;</code> ligatures</span>
                </label>
              </div>
            </div>

            <!-- Live Writing Specimen -->
            <div class="specimen-box">
              <div class="specimen-head">
                <span>Live Editor Preview</span>
                <span class="mono">{activeTheme.name} · {activeEditorFont.name} {appearance.editorFontSize}px</span>
              </div>
              <div class="specimen-code">
                <div><span class="sp-h"># Technical Architecture</span></div>
                <div>Write clean notes with <span class="sp-str">äöüß</span>, inline <span class="sp-code">`code`</span>, and <span class="sp-kw">func</span> <span class="sp-fn">render</span>(x != <span class="sp-num">0</span>) =&gt; <span class="sp-str">"ready"</span></div>
              </div>
            </div>
          </section>
        {:else if activeTab === 'license'}
          <div class="status-card" class:enterprise={licenseStatus.valid} class:bad={licenseStatus.mode === 'expired' || licenseStatus.mode === 'invalid'}>
            <div class="status-row">
              <strong>
                {#if licenseStatus.valid}
                  Enterprise License Active
                {:else if licenseStatus.mode === 'expired'}
                  Enterprise License Expired
                {:else if licenseStatus.mode === 'invalid'}
                  Invalid License File
                {:else}
                  Community Edition (Offline)
                {/if}
              </strong>
              <span class="pill">{licenseStatus.mode.toUpperCase()}</span>
            </div>

            {#if licenseStatus.license}
              <div class="meta-grid">
                <div><span>Organization</span><strong>{licenseStatus.license.organization}</strong></div>
                <div><span>Seats</span><strong>{licenseStatus.license.seats}</strong></div>
                {#if licenseStatus.license.seatEmail}
                  <div><span>Assigned Seat</span><strong class="mono">{licenseStatus.license.seatEmail}</strong></div>
                {/if}
                <div>
                  <span>Expires</span>
                  <strong class="mono">
                    {licenseStatus.license.expiresAt.slice(0, 10)}
                    {#if licenseStatus.valid}({licenseStatus.daysRemaining}d left){/if}
                  </strong>
                </div>
              </div>

              {#if licenseStatus.features.length > 0}
                <div class="feature-row">
                  {#each licenseStatus.features as feat (feat)}
                    <span class="feat-pill">✓ {feat}</span>
                  {/each}
                </div>
              {/if}
            {:else}
              <p class="muted">
                All core Markdown, KaTeX, Code Notes, Snippets, HTML/PDF Export, and Git features work offline. Import a signed <code>.tnotes-license</code> file issued by your organization's License Portal to activate Enterprise seats.
              </p>
            {/if}

            {#if licenseStatus.error}
              <div class="error-box">{licenseStatus.error}</div>
            {/if}
          </div>

          {#if licenseError}
            <div class="error-box">{licenseError}</div>
          {/if}

          <div class="actions-row">
            <button type="button" class="btn primary" disabled={licenseBusy} onclick={() => void handleImportFile()}>
              Import .tnotes-license File...
            </button>
            <button type="button" class="btn" onclick={() => (showPasteBox = !showPasteBox)}>
              {showPasteBox ? 'Hide Paste' : 'Paste License JSON'}
            </button>
            {#if licenseStatus.mode !== 'community'}
              <button
                type="button"
                class="btn danger"
                disabled={licenseBusy}
                onclick={() => void onRemoveLicense()}
              >
                Remove
              </button>
            {/if}
          </div>

          {#if showPasteBox}
            <form class="paste-form" onsubmit={handleInstallText}>
              <textarea
                bind:value={licenseText}
                rows="6"
                class="mono"
                placeholder={'{\n  "version": 1,\n  "payload": "...",\n  "signature": "..."\n}'}
              ></textarea>
              <div class="row-end">
                <button type="submit" class="btn primary" disabled={licenseBusy || !licenseText.trim()}>
                  Verify &amp; Install Offline
                </button>
              </div>
            </form>
          {/if}

          <div class="footnote">
            Verified 100% locally via embedded Ed25519 public key — zero network phone-home.
          </div>
        {:else}
          <form class="update-form" onsubmit={handleCheckUpdates}>
            <label class="field">
              <span>Release Manifest URL (JSON)</span>
              <input bind:value={manifestUrl} class="mono" placeholder="https://.../manifest.json" />
            </label>
            <div class="actions-row">
              <button type="submit" class="btn primary" disabled={updateBusy}>
                {updateBusy ? 'Checking...' : 'Check for Updates'}
              </button>
            </div>
          </form>

          {#if updateError}
            <div class="error-box">{updateError}</div>
          {/if}

          {#if updateResult}
            <div class="status-card" class:enterprise={updateResult.updateAvailable}>
              <div class="status-row">
                <strong>
                  {#if updateResult.updateAvailable}
                    Update Available: v{updateResult.latestVersion}
                  {:else}
                    You are up to date (v{updateResult.currentVersion})
                  {/if}
                </strong>
                <span class="pill">{updateResult.platform}</span>
              </div>

              {#if updateResult.releaseNotes}
                <p class="notes">{updateResult.releaseNotes}</p>
              {/if}

              {#if updateResult.artifact}
                <div class="hash-line">
                  <span>Expected SHA-256:</span>
                  <code class="mono">{updateResult.artifact.sha256}</code>
                </div>
                {#if updateResult.updateAvailable}
                  <button
                    type="button"
                    class="btn primary"
                    disabled={updateBusy}
                    onclick={() => void handleDownload()}
                  >
                    {updateBusy ? 'Downloading & Verifying...' : 'Download & Verify SHA-256'}
                  </button>
                {/if}
              {:else}
                <p class="muted">No release artifact listed for <code>{updateResult.platform}</code>.</p>
              {/if}
            </div>
          {/if}

          {#if downloadResult}
            <div class="ok-box">
              <strong>✓ SHA-256 Verified!</strong>
              <div class="mono small-path">Saved to: {downloadResult.filePath}</div>
              <div class="actions-row" style="margin-top: 6px;">
                <button type="button" class="btn primary" onclick={() => void handleLaunch()}>
                  Launch Installer / Open Folder
                </button>
              </div>
            </div>
          {/if}
        {/if}
      </div>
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
    padding: 20px;
  }

  .modal {
    width: min(820px, 94vw);
    max-height: 86vh;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 14px;
    box-shadow: var(--shadow-modal);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .modal-header {
    padding: 16px 20px 14px 20px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .modal-header h2 {
    margin: 0 0 3px 0;
    font-size: 16px;
    font-weight: 650;
    letter-spacing: -0.015em;
    color: var(--text-heading);
  }

  .subtitle {
    margin: 0;
    font-size: 12px;
    color: var(--text-muted);
  }

  .subtitle code {
    font-family: var(--font-mono);
    color: var(--accent);
    font-size: 11.5px;
  }

  .close-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    width: 28px;
    height: 28px;
    border-radius: 7px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 120ms ease, color 120ms ease;
  }

  .close-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .tabs {
    display: flex;
    background: var(--bg-sidebar);
    border-bottom: 1px solid var(--border-subtle);
    padding: 0 12px;
    gap: 4px;
    flex-shrink: 0;
  }

  .tabs button {
    background: transparent;
    border: none;
    border-bottom: 2px solid transparent;
    padding: 10px 14px;
    font-size: 12.5px;
    font-weight: 550;
    color: var(--text-muted);
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    transition: color 120ms ease, border-color 120ms ease;
  }

  .tabs button:hover {
    color: var(--text-primary);
  }

  .tabs button.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }

  .body {
    padding: 18px 20px 22px 20px;
    display: flex;
    flex-direction: column;
    gap: 18px;
    overflow-y: auto;
    min-height: 0;
  }

  .pref-section {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .section-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .section-head h3 {
    margin: 0;
    font-size: 13.5px;
    font-weight: 650;
    color: var(--text-heading);
  }

  .section-desc {
    margin: 2px 0 0 0;
    font-size: 12px;
    color: var(--text-muted);
  }

  .segmented {
    display: inline-flex;
    background: var(--bg-input);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
    padding: 2px;
    gap: 2px;
  }

  .segmented.full {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    width: 100%;
  }

  .segmented button {
    background: transparent;
    border: none;
    border-radius: 5px;
    padding: 4px 9px;
    font-size: 11.5px;
    font-weight: 500;
    color: var(--text-muted);
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    transition: background 120ms ease, color 120ms ease;
  }

  .segmented button.active {
    background: var(--bg-elevated);
    color: var(--text-heading);
    box-shadow: var(--shadow-card);
  }

  .theme-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(174px, 1fr));
    gap: 10px;
  }

  .theme-card {
    background: var(--bg-panel);
    border: 1.5px solid var(--border-subtle);
    border-radius: 10px;
    padding: 8px;
    text-align: left;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 7px;
    transition: border-color 120ms ease, transform 120ms ease, box-shadow 120ms ease;
  }

  .theme-card:hover {
    border-color: var(--border-strong);
    transform: translateY(-1px);
  }

  .theme-card.selected {
    border-color: var(--accent);
    box-shadow: 0 0 0 2px var(--accent-soft);
  }

  .theme-preview {
    height: 52px;
    border-radius: 6px;
    border: 1px solid transparent;
    display: grid;
    grid-template-columns: 32px 1fr;
    overflow: hidden;
  }

  .tp-sidebar {
    border-right: 1px solid transparent;
    padding: 7px 6px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .tp-dot {
    width: 8px;
    height: 8px;
    border-radius: 999px;
  }

  .tp-bar {
    height: 3px;
    width: 100%;
    border-radius: 2px;
    opacity: 0.45;
  }

  .tp-bar.short {
    width: 65%;
  }

  .tp-editor {
    padding: 8px 9px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 5px;
  }

  .tp-line {
    height: 4px;
    border-radius: 2px;
    opacity: 0.9;
  }

  .theme-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .theme-name {
    font-size: 12px;
    font-weight: 600;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .kind-pill {
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-muted);
    background: var(--bg-input);
    padding: 1px 5px;
    border-radius: 4px;
    flex-shrink: 0;
  }

  .selected-badge {
    width: 17px;
    height: 17px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--text-on-accent);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .font-group-label {
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .font-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
    gap: 8px;
  }

  .font-card {
    background: var(--bg-panel);
    border: 1.5px solid var(--border-subtle);
    border-radius: 9px;
    padding: 9px 11px;
    text-align: left;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 5px;
    transition: border-color 120ms ease, background 120ms ease;
  }

  .font-card:hover {
    border-color: var(--border-strong);
  }

  .font-card.selected {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .font-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .font-name {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-heading);
  }

  .font-sample {
    font-size: 12px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .controls-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    margin-top: 6px;
  }

  .control-card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 9px;
    padding: 10px 12px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .control-label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--text-secondary);
  }

  .slider-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .slider-row input[type='range'] {
    flex: 1;
    accent-color: var(--accent);
  }

  .step-btn {
    width: 24px;
    height: 24px;
    border-radius: 6px;
    border: 1px solid var(--border-strong);
    background: var(--bg-input);
    color: var(--text-primary);
    font-weight: 600;
    cursor: pointer;
  }

  .step-btn:hover {
    border-color: var(--accent);
  }

  .clean-select {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 6px 8px;
    font-size: 12px;
    color: var(--text-primary);
  }

  .switch-row {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    color: var(--text-primary);
    cursor: pointer;
    padding-top: 2px;
  }

  .switch-row input {
    accent-color: var(--accent);
  }

  .switch-row code {
    font-family: var(--font-editor);
    font-feature-settings: var(--editor-font-ligatures);
    color: var(--accent);
    background: var(--bg-input);
    padding: 1px 4px;
    border-radius: 4px;
  }

  .specimen-box {
    border: 1px solid var(--border-subtle);
    border-radius: 10px;
    overflow: hidden;
    background: var(--bg-editor);
    margin-top: 4px;
  }

  .specimen-head {
    padding: 6px 12px;
    background: var(--bg-code-header);
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    color: var(--text-muted);
  }

  .specimen-code {
    padding: 12px 14px;
    font-family: var(--font-editor);
    font-size: var(--editor-font-size);
    line-height: var(--editor-line-height);
    font-feature-settings: var(--editor-font-ligatures);
    color: var(--text-primary);
  }

  .sp-h { color: var(--syn-heading1); font-weight: 700; }
  .sp-kw { color: var(--syn-keyword); }
  .sp-fn { color: var(--syn-func); }
  .sp-str { color: var(--syn-string); }
  .sp-num { color: var(--syn-number); }
  .sp-code { color: var(--syn-code); }

  .status-card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 10px;
    padding: 14px 16px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .status-card.enterprise {
    border-color: var(--success);
  }

  .status-card.bad {
    border-color: var(--danger);
  }

  .status-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
  }

  .pill {
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
  }

  .meta-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px 14px;
    font-size: 12px;
  }

  .meta-grid span {
    display: block;
    font-size: 10.5px;
    color: var(--text-muted);
  }

  .feature-row {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
  }

  .feat-pill {
    font-family: var(--font-mono);
    font-size: 10.5px;
    padding: 2px 7px;
    border-radius: 5px;
    background: var(--success-soft);
    color: var(--success);
  }

  .muted,
  .notes {
    margin: 0;
    font-size: 12.5px;
    color: var(--text-secondary);
    line-height: 1.55;
  }

  .actions-row {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .row-end {
    display: flex;
    justify-content: flex-end;
  }

  .paste-form,
  .update-form {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 5px;
    font-size: 12px;
    font-weight: 500;
    color: var(--text-secondary);
  }

  .field input,
  .paste-form textarea {
    width: 100%;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    padding: 8px 10px;
    font-size: 12px;
    color: var(--text-primary);
  }

  .hash-line {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11px;
    color: var(--text-muted);
  }

  .hash-line code {
    word-break: break-all;
    color: var(--text-secondary);
    background: var(--bg-input);
    padding: 5px 8px;
    border-radius: 5px;
  }

  .error-box {
    padding: 9px 12px;
    border-radius: 7px;
    background: var(--danger-soft);
    border: 1px solid var(--danger);
    color: var(--danger);
    font-size: 12px;
  }

  .ok-box {
    padding: 12px 14px;
    border-radius: 8px;
    background: var(--success-soft);
    border: 1px solid var(--success);
    color: var(--success);
    font-size: 12px;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .small-path {
    font-size: 11px;
    word-break: break-all;
    color: var(--text-primary);
  }

  .footnote {
    font-size: 11.5px;
    color: var(--text-muted);
    text-align: center;
  }

  .btn {
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    padding: 7px 14px;
    font-size: 12px;
    font-weight: 550;
    color: var(--text-primary);
    cursor: pointer;
    transition: background 120ms ease, border-color 120ms ease;
  }

  .btn:hover:not(:disabled) {
    border-color: var(--accent);
  }

  .btn.subtle {
    background: transparent;
    border-color: var(--border-subtle);
    color: var(--text-secondary);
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

  .btn.danger:hover {
    border-color: var(--danger);
    color: var(--danger);
  }

  .btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .mono {
    font-family: var(--font-mono);
  }
</style>
