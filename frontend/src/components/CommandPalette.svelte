<script lang="ts">
  import type { CommandItem, FileNode, PaletteMode } from '../lib/types';

  interface Props {
    open: boolean;
    mode: PaletteMode;
    files: FileNode[];
    commands: CommandItem[];
    onClose: () => void;
    onOpenFile: (path: string) => void;
  }

  let { open, mode, files, commands, onClose, onOpenFile }: Props = $props();

  let query = $state('');
  let selectedIndex = $state(0);
  let inputEl: HTMLInputElement | undefined = $state();
  let resultsEl: HTMLDivElement | undefined = $state();

  $effect(() => {
    if (open) {
      query = mode === 'commands' ? '>' : '';
      selectedIndex = 0;
      queueMicrotask(() => {
        inputEl?.focus();
        const len = inputEl?.value.length ?? 0;
        inputEl?.setSelectionRange(len, len);
      });
    }
  });

  // Keep keyboard-selected item visible when scrolling through long lists (BUG-12.9).
  $effect(() => {
    const idx = selectedIndex;
    const isOpen = open;
    if (!isOpen || !resultsEl) return;
    queueMicrotask(() => {
      const items = resultsEl?.querySelectorAll<HTMLElement>('.item');
      items?.[idx]?.scrollIntoView({ block: 'nearest' });
    });
  });

  function flattenFiles(nodes: FileNode[]): FileNode[] {
    const result: FileNode[] = [];
    for (const node of nodes) {
      if (node.isDir) {
        if (node.children) result.push(...flattenFiles(node.children));
      } else {
        result.push(node);
      }
    }
    return result;
  }

  let isCommandSearch = $derived(query.startsWith('>'));
  let searchTerm = $derived((isCommandSearch ? query.slice(1) : query).trim().toLowerCase());

  let flatFiles = $derived(flattenFiles(files));

  let matchedFiles = $derived.by(() => {
    if (isCommandSearch) return [];
    if (!searchTerm) return flatFiles.slice(0, 40);
    return flatFiles
      .filter(
        (f) =>
          f.path.toLowerCase().includes(searchTerm) ||
          f.name.toLowerCase().includes(searchTerm)
      )
      .slice(0, 40);
  });

  let matchedCommands = $derived.by(() => {
    if (!isCommandSearch) return [];
    if (!searchTerm) return commands;
    return commands.filter(
      (c) =>
        c.label.toLowerCase().includes(searchTerm) ||
        c.category.toLowerCase().includes(searchTerm)
    );
  });

  let totalItems = $derived(isCommandSearch ? matchedCommands.length : matchedFiles.length);

  $effect(() => {
    if (selectedIndex >= totalItems) {
      selectedIndex = Math.max(0, totalItems - 1);
    }
  });

  function executeSelected() {
    if (isCommandSearch) {
      const cmd = matchedCommands[selectedIndex];
      if (cmd) {
        onClose();
        void cmd.run();
      }
    } else {
      const file = matchedFiles[selectedIndex];
      if (file) {
        onClose();
        onOpenFile(file.path);
      }
    }
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault();
      onClose();
      return;
    }
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      if (totalItems > 0) selectedIndex = (selectedIndex + 1) % totalItems;
      return;
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault();
      if (totalItems > 0) selectedIndex = (selectedIndex - 1 + totalItems) % totalItems;
      return;
    }
    if (e.key === 'Enter') {
      e.preventDefault();
      executeSelected();
    }
  }
</script>

{#if open}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="backdrop" onclick={onClose}>
    <div
      class="palette"
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      aria-label="Command Palette"
      tabindex="-1"
    >
      <div class="input-row">
        <span class="prompt-icon">{isCommandSearch ? '⌘' : '⌕'}</span>
        <input
          bind:this={inputEl}
          bind:value={query}
          class="palette-input"
          placeholder="Type file name or '>' for commands..."
          onkeydown={handleKeyDown}
        />
        <span class="hint">ESC</span>
      </div>

      <div class="results" bind:this={resultsEl}>
        {#if totalItems === 0}
          <div class="empty">No matching {isCommandSearch ? 'commands' : 'files'}.</div>
        {:else if isCommandSearch}
          {#each matchedCommands as cmd, idx (cmd.id)}
            <button
              type="button"
              class="item"
              class:selected={idx === selectedIndex}
              onmouseenter={() => (selectedIndex = idx)}
              onclick={() => {
                onClose();
                void cmd.run();
              }}
            >
              <span class="item-main">
                <span class="item-cat">{cmd.category}</span>
                <span class="item-label">{cmd.label}</span>
              </span>
              {#if cmd.shortcut}
                <kbd class="shortcut">{cmd.shortcut}</kbd>
              {/if}
            </button>
          {/each}
        {:else}
          {#each matchedFiles as file, idx (file.path)}
            <button
              type="button"
              class="item"
              class:selected={idx === selectedIndex}
              onmouseenter={() => (selectedIndex = idx)}
              onclick={() => {
                onClose();
                onOpenFile(file.path);
              }}
            >
              <span class="item-main">
                <span class="item-label">{file.name}</span>
                <span class="item-path">{file.path}</span>
              </span>
            </button>
          {/each}
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(5, 8, 15, 0.62);
    backdrop-filter: blur(2px);
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding-top: 12vh;
    z-index: 1000;
  }

  .palette {
    width: min(620px, 90vw);
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
    overflow: hidden;
  }

  .input-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .prompt-icon {
    color: var(--accent);
    font-size: 14px;
    width: 18px;
    text-align: center;
  }

  .palette-input {
    flex: 1;
    background: transparent;
    border: none;
    outline: none;
    font-size: 14px;
    color: var(--text-primary);
  }

  .hint {
    font-size: 10.5px;
    font-family: var(--font-mono);
    color: var(--text-muted);
    padding: 2px 6px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
  }

  .results {
    max-height: 360px;
    overflow-y: auto;
    padding: 6px;
  }

  .empty {
    padding: 22px;
    text-align: center;
    color: var(--text-muted);
    font-size: 12.5px;
  }

  .item {
    width: 100%;
    background: transparent;
    border: none;
    border-radius: 6px;
    padding: 8px 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    cursor: pointer;
    text-align: left;
    color: var(--text-secondary);
  }

  .item.selected {
    background: var(--bg-active);
    color: #f8fafc;
  }

  .item-main {
    display: flex;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
  }

  .item-cat {
    font-size: 11px;
    color: var(--accent);
    font-weight: 600;
    flex-shrink: 0;
  }

  .item-label {
    font-size: 13px;
    font-weight: 500;
    color: inherit;
    white-space: nowrap;
  }

  .item-path {
    font-size: 11.5px;
    color: var(--text-muted);
    font-family: var(--font-mono);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .shortcut {
    font-family: var(--font-mono);
    font-size: 11px;
    padding: 2px 6px;
    border-radius: 4px;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    color: var(--text-secondary);
    flex-shrink: 0;
  }
</style>
