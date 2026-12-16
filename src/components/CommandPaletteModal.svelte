<script lang="ts">
  import { PROJECT } from '../data/content';
  import { THEME_PRESETS } from '../data/themes';
  import Icons from './Icons.svelte';

  interface Props {
    open: boolean;
    activeThemeId: string;
    onClose: () => void;
    onSelectTheme: (id: string) => void;
    onNotify: (msg: string) => void;
  }

  let { open, activeThemeId, onClose, onSelectTheme, onNotify }: Props = $props();

  let query = $state('');
  let selectedIdx = $state(0);
  let inputEl: HTMLInputElement | undefined = $state();

  interface PaletteCommand {
    id: string;
    group: string;
    label: string;
    hint?: string;
    run: () => void;
  }

  let commands = $derived.by<PaletteCommand[]>(() => {
    const base: PaletteCommand[] = [
      {
        id: 'gh-open',
        group: 'GitHub',
        label: 'Open TNotes repository on GitHub',
        hint: 'fmilleschitz/TNotes',
        run: () => window.open(PROJECT.repoUrl, '_blank', 'noopener,noreferrer'),
      },
      {
        id: 'gh-clone',
        group: 'GitHub',
        label: 'Copy git clone command',
        hint: 'Clipboard',
        run: () => {
          void navigator.clipboard?.writeText(PROJECT.cloneCmd).catch(() => {});
          onNotify('Copied git clone command');
        },
      },
      {
        id: 'nav-features',
        group: 'Section',
        label: 'Go to Capabilities',
        run: () => document.getElementById('features')?.scrollIntoView({ behavior: 'smooth' }),
      },
      {
        id: 'nav-workflows',
        group: 'Section',
        label: 'Go to Git and team workspaces',
        run: () => document.getElementById('workflows')?.scrollIntoView({ behavior: 'smooth' }),
      },
      {
        id: 'nav-themes',
        group: 'Section',
        label: 'Go to 14 color schemes and fonts',
        run: () => document.getElementById('themes')?.scrollIntoView({ behavior: 'smooth' }),
      },
      {
        id: 'nav-arch',
        group: 'Section',
        label: 'Go to Architecture and keyboard shortcuts',
        run: () => document.getElementById('architecture')?.scrollIntoView({ behavior: 'smooth' }),
      },
      {
        id: 'nav-start',
        group: 'Section',
        label: 'Go to Build from source',
        run: () => document.getElementById('get-started')?.scrollIntoView({ behavior: 'smooth' }),
      },
    ];

    for (const t of THEME_PRESETS) {
      base.push({
        id: `theme-${t.id}`,
        group: 'Theme',
        label: `Switch preview theme to ${t.name}`,
        hint: t.id === activeThemeId ? 'Active' : t.kind === 'dark' ? 'Dark' : 'Light',
        run: () => {
          onSelectTheme(t.id);
          onNotify(`Theme set to ${t.name}`);
        },
      });
    }

    return base;
  });

  let filtered = $derived.by(() => {
    const q = query.trim().toLowerCase();
    if (!q) return commands;
    return commands.filter(
      (c) =>
        c.label.toLowerCase().includes(q) ||
        c.group.toLowerCase().includes(q) ||
        (c.hint?.toLowerCase().includes(q) ?? false)
    );
  });

  $effect(() => {
    if (open) {
      query = '';
      selectedIdx = 0;
      setTimeout(() => inputEl?.focus(), 10);
    }
  });

  $effect(() => {
    if (selectedIdx >= filtered.length) {
      selectedIdx = Math.max(0, filtered.length - 1);
    }
  });

  function execute(cmd: PaletteCommand) {
    cmd.run();
    onClose();
  }

  function onKeydown(e: KeyboardEvent) {
    if (!open) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      onClose();
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      selectedIdx = filtered.length ? (selectedIdx + 1) % filtered.length : 0;
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      selectedIdx = filtered.length ? (selectedIdx - 1 + filtered.length) % filtered.length : 0;
    } else if (e.key === 'Enter' && filtered[selectedIdx]) {
      e.preventDefault();
      execute(filtered[selectedIdx]);
    }
  }
</script>

<svelte:window onkeydown={onKeydown} />

{#if open}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="backdrop" onclick={onClose}>
    <div
      class="palette"
      role="dialog"
      tabindex="-1"
      aria-modal="true"
      aria-label="Command palette"
      onclick={(e) => e.stopPropagation()}
    >
      <div class="palette-input-row">
        <Icons name="search" size={16} />
        <input
          bind:this={inputEl}
          bind:value={query}
          type="text"
          placeholder="Search sections, GitHub actions, or switch among 14 themes..."
        />
        <span class="keycap">Esc</span>
      </div>

      <div class="palette-list">
        {#if filtered.length === 0}
          <div class="empty">No command matches "{query}". Try searching for a section or theme name.</div>
        {:else}
          {#each filtered as item, idx (item.id)}
            <button
              type="button"
              class="palette-item"
              class:selected={idx === selectedIdx}
              onmouseenter={() => (selectedIdx = idx)}
              onclick={() => execute(item)}
            >
              <span class="item-group">{item.group}</span>
              <span class="item-label">{item.label}</span>
              {#if item.hint}
                <span class="item-hint">{item.hint}</span>
              {/if}
            </button>
          {/each}
        {/if}
      </div>

      <div class="palette-footer">
        <span>Use Up and Down arrows to move, Enter to run.</span>
        <span>Mirrors TNotes' Ctrl+Shift+P palette</span>
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 120;
    background: rgba(4, 6, 11, 0.72);
    backdrop-filter: blur(6px);
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 12vh 18px 24px 18px;
    animation: fadeIn 0.14s ease;
  }

  @keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  .palette {
    width: 100%;
    max-width: 580px;
    border-radius: 12px;
    overflow: hidden;
    background: var(--sheet);
    border: 1px solid var(--rule-strong);
    box-shadow: 0 28px 72px -16px rgba(0, 0, 0, 0.8);
    animation: popIn 0.18s var(--ease-standard);
  }

  @keyframes popIn {
    from { opacity: 0; transform: translateY(-8px) scale(0.985); }
    to { opacity: 1; transform: translateY(0) scale(1); }
  }

  .palette-input-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 13px 16px;
    border-bottom: 1px solid var(--rule);
    color: var(--slate-muted);
  }

  .palette-input-row input {
    flex: 1;
    border: none;
    outline: none;
    background: transparent;
    color: var(--ink);
    font-size: 14.5px;
  }

  .palette-list {
    max-height: 340px;
    overflow-y: auto;
    padding: 6px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .palette-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 9px 11px;
    border-radius: 7px;
    border: none;
    background: transparent;
    color: var(--ink);
    text-align: left;
    cursor: pointer;
    font-size: 13.5px;
  }

  .palette-item.selected {
    background: var(--cobalt-tint);
    color: var(--cobalt);
  }

  .item-group {
    font-size: 11.5px;
    font-weight: 500;
    color: var(--slate-muted);
    background: var(--sheet-muted);
    padding: 2px 8px;
    border-radius: 5px;
    min-width: 68px;
    text-align: center;
  }

  .palette-item.selected .item-group {
    background: rgba(56, 189, 248, 0.16);
    color: var(--cobalt);
  }

  .item-label {
    flex: 1;
  }

  .item-hint {
    font-size: 12px;
    color: var(--slate-muted);
  }

  .empty {
    padding: 24px 16px;
    text-align: center;
    color: var(--slate-muted);
    font-size: 13.5px;
  }

  .palette-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    padding: 9px 16px;
    background: var(--canvas);
    border-top: 1px solid var(--rule);
    font-size: 12px;
    color: var(--slate-muted);
  }
</style>
