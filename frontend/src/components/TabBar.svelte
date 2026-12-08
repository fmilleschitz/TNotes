<script lang="ts">
  import type { OpenTab } from '../lib/types';

  interface Props {
    tabs: OpenTab[];
    activePath: string | null;
    onSelect: (path: string) => void;
    onClose: (path: string) => void;
    onSave: (path: string) => void;
  }

  let { tabs, activePath, onSelect, onClose, onSave }: Props = $props();

  function handleMouseDown(e: MouseEvent, path: string) {
    if (e.button === 1) {
      e.preventDefault();
      onClose(path);
    }
  }
</script>

<div class="tabbar" role="tablist" aria-label="Open documents">
  {#if tabs.length === 0}
    <div class="empty-bar">TNotes — Technical Documentation Editor</div>
  {:else}
    <div class="tabs-scroll">
      {#each tabs as tab (tab.path)}
        {@const isActive = tab.path === activePath}
        <div
          class="tab"
          class:active={isActive}
          role="tab"
          tabindex={isActive ? 0 : -1}
          aria-selected={isActive}
          title={tab.path}
          onclick={() => onSelect(tab.path)}
          onmousedown={(e) => handleMouseDown(e, tab.path)}
          onkeydown={(e) => {
            if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault();
              onSelect(tab.path);
            }
          }}
        >
          <span class="tab-name">{tab.name}</span>
          {#if tab.dirty}
            <button
              type="button"
              class="dirty-dot"
              title="Unsaved changes — click to save (Ctrl+S)"
              onclick={(e) => {
                e.stopPropagation();
                onSave(tab.path);
              }}
            >
              ●
            </button>
          {/if}
          <button
            type="button"
            class="close-btn"
            aria-label={`Close ${tab.name}`}
            onclick={(e) => {
              e.stopPropagation();
              onClose(tab.path);
            }}
          >
            ×
          </button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .tabbar {
    height: var(--topbar-height);
    background: var(--bg-sidebar);
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    align-items: stretch;
    min-width: 0;
    user-select: none;
    flex-shrink: 0;
  }

  .empty-bar {
    display: flex;
    align-items: center;
    padding: 0 16px;
    font-size: 12px;
    color: var(--text-muted);
  }

  .tabs-scroll {
    display: flex;
    align-items: stretch;
    overflow-x: auto;
    min-width: 0;
    flex: 1;
  }

  .tabs-scroll::-webkit-scrollbar {
    height: 3px;
  }

  .tab {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 10px 0 14px;
    border-right: 1px solid var(--border-subtle);
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 12.5px;
    white-space: nowrap;
    position: relative;
    transition: background 100ms ease, color 100ms ease;
    background: transparent;
  }

  .tab:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .tab.active {
    background: var(--bg-editor);
    color: var(--text-primary);
  }

  .tab.active::after {
    content: '';
    position: absolute;
    left: 0;
    right: 0;
    top: 0;
    height: 2px;
    background: var(--accent);
  }

  .tab-name {
    max-width: 180px;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dirty-dot {
    background: transparent;
    border: none;
    color: var(--dirty);
    font-size: 10px;
    line-height: 1;
    padding: 2px;
    cursor: pointer;
  }

  .close-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    font-size: 15px;
    line-height: 1;
    width: 18px;
    height: 18px;
    border-radius: 4px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    opacity: 0.65;
  }

  .close-btn:hover {
    opacity: 1;
    background: rgba(248, 113, 113, 0.16);
    color: var(--danger);
  }
</style>
