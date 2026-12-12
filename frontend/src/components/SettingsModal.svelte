<script lang="ts">
  import type {
    AppVersionInfo,
    LicenseStatus,
    UpdateCheckResult,
    UpdateDownloadResult,
  } from '../lib/types';

  interface Props {
    open: boolean;
    initialTab: 'license' | 'updates';
    licenseStatus: LicenseStatus;
    appVersion: AppVersionInfo;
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
    licenseStatus,
    appVersion,
    onImportLicenseFile,
    onInstallLicenseText,
    onRemoveLicense,
    onCheckUpdates,
    onDownloadUpdate,
    onLaunchUpdate,
    onClose,
  }: Props = $props();

  let activeTab = $state<'license' | 'updates'>('license');
  let showPasteBox = $state(false);
  let licenseText = $state('');
  let licenseError = $state('');
  let licenseBusy = $state(false);

  let manifestUrl = $state('');
  let updateResult = $state<UpdateCheckResult | null>(null);
  let downloadResult = $state<UpdateDownloadResult | null>(null);
  let updateError = $state('');
  let updateBusy = $state(false);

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
      aria-label="Enterprise License and Updates"
      tabindex="-1"
    >
      <div class="modal-header">
        <div>
          <h2>TNotes Enterprise &amp; Release</h2>
          <p class="subtitle">
            Version <code>v{appVersion.version}</code> · <code>{appVersion.platform}</code>
          </p>
        </div>
        <button type="button" class="close-btn" onclick={onClose} aria-label="Close">×</button>
      </div>

      <div class="tabs">
        <button type="button" class:active={activeTab === 'license'} onclick={() => (activeTab = 'license')}>
          Enterprise License (Offline Ed25519)
        </button>
        <button type="button" class:active={activeTab === 'updates'} onclick={() => (activeTab = 'updates')}>
          Auto-Updater (SHA-256)
        </button>
      </div>

      <div class="body">
        {#if activeTab === 'license'}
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
    background: rgba(5, 8, 15, 0.68);
    backdrop-filter: blur(2px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    width: min(580px, 92vw);
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 11px;
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
    overflow: hidden;
  }

  .modal-header {
    padding: 15px 18px 12px 18px;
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

  .tabs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border-subtle);
  }

  .tabs button {
    background: transparent;
    border: none;
    border-bottom: 2px solid transparent;
    padding: 10px 12px;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-muted);
    cursor: pointer;
  }

  .tabs button.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
    background: rgba(56, 189, 248, 0.06);
  }

  .body {
    padding: 16px 18px 18px 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .status-card {
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    border-radius: 8px;
    padding: 13px 14px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .status-card.enterprise {
    border-color: rgba(52, 211, 153, 0.4);
  }

  .status-card.bad {
    border-color: rgba(248, 113, 113, 0.45);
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
    padding: 2px 7px;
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
    border-radius: 4px;
    background: rgba(52, 211, 153, 0.12);
    color: var(--success);
  }

  .muted,
  .notes {
    margin: 0;
    font-size: 12px;
    color: var(--text-secondary);
    line-height: 1.5;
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
    gap: 8px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 11.5px;
    color: var(--text-secondary);
  }

  .field input,
  .paste-form textarea {
    width: 100%;
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 7px 9px;
    font-size: 12px;
    color: var(--text-primary);
    outline: none;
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
    background: var(--bg-app);
    padding: 4px 6px;
    border-radius: 4px;
  }

  .error-box {
    padding: 8px 10px;
    border-radius: 6px;
    background: rgba(248, 113, 113, 0.14);
    border: 1px solid rgba(248, 113, 113, 0.4);
    color: var(--danger);
    font-size: 12px;
  }

  .ok-box {
    padding: 10px 12px;
    border-radius: 6px;
    background: rgba(52, 211, 153, 0.12);
    border: 1px solid rgba(52, 211, 153, 0.4);
    color: var(--success);
    font-size: 12px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .small-path {
    font-size: 11px;
    word-break: break-all;
    color: var(--text-primary);
  }

  .footnote {
    font-size: 11px;
    color: var(--text-muted);
    text-align: center;
  }

  .btn {
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 7px 13px;
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
  }

  .btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: #082f49;
    font-weight: 650;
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
