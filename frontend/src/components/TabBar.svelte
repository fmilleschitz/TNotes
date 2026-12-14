<script lang="ts">
  import type { OpenTab } from '../lib/types';
  import Icon from './Icon.svelte';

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

  function isMarkdown(ext: string): boolean {
    return ext === '.md' || ext === '.markdown' || ext === '.mdx' || ext === '';
  }
</script>

<div class="tabbar" role="tablist" aria-label="Open documents">
  {#if tabs.length === 0}
    <div class="empty-bar">
      <span class="empty-brand">TNotes</span>
      <span class="empty-sep">·</span>
      <span>Technical Documentation Editor</span>
    </div>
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
          <span class="tab-icon" class:md={isMarkdown(tab.extension)}>
            <Icon name={isMarkdown(tab.extension) ? 'file-text' : 'file-code'} size={13} />
          </span>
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
            <Icon name="x" size={12} strokeWidth={2} />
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
    align-items: flex-end;
    min-width: 0;
    user-select: none;
    flex-shrink: 0;
    padding: 0 8px;
  }

  .empty-bar {
    display: flex;
    align-items: center;
    height: 100%;
    gap: 8px;
    padding: 0 8px;
    font-size: 12px;
    color: var(--text-muted);
  }

  .empty-brand {
    font-weight: 650;
    color: var(--text-secondary);
    letter-spacing: -0.01em;
  }

  .empty-sep {
    opacity: 0.45;
  }

  .tabs-scroll {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    overflow-x: auto;
    min-width: 0;
    flex: 1;
    height: 100%;
    padding-top: 5px;
  }

  .tabs-scroll::-webkit-scrollbar {
    height: 3px;
  }

  .tab {
    display: flex;
    align-items: center;
    gap: 7px;
    height: 34px;
    padding: 0 8px 0 12px;
    border-radius: 8px 8px 0 0;
    border: 1px solid transparent;
    border-bottom: none;
    color: var(--text-muted);
    cursor: pointer;
    font-size: 12.5px;
    font-weight: 500;
    white-space: nowrap;
    position: relative;
    transition: background 110ms ease, color 110ms ease;
    background: transparent;
  }

  .tab:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .tab.active {
    background: var(--bg-editor);
    color: var(--text-heading);
    border-color: var(--border-subtle);
    margin-bottom: -1px;
    padding-bottom: 1px;
  }

  .tab-icon {
    display: inline-flex;
    color: var(--text-muted);
    opacity: 0.85;
  }

  .tab.active .tab-icon.md {
    color: var(--accent);
    opacity: 1;
  }

  .tab-name {
    max-width: 185px;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dirty-dot {
    background: transparent;
    border: none;
    color: var(--dirty);
    font-size: 9px;
    line-height: 1;
    padding: 2px;
    cursor: pointer;
  }

  .close-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    width: 19px;
    height: 19px;
    border-radius: 5px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    opacity: 0;
    transition: opacity 100ms ease, background 100ms ease, color 100ms ease;
  }

  .tab:hover .close-btn,
  .tab.active .close-btn {
    opacity: 0.72;
  }

  .close-btn:hover {
    opacity: 1 !important;
    background: var(--danger-soft);
    color: var(--danger);
  }
</style>
