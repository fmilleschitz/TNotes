<script lang="ts">
  import type { FileNode } from '../lib/types';
  import FileTreeNode from './FileTreeNode.svelte';
  import Icon from './Icon.svelte';

  interface Props {
    node: FileNode;
    depth: number;
    activePath: string | null;
    dirtyPaths: Set<string>;
    expandedDirs: Set<string>;
    onToggleDir: (path: string) => void;
    onOpenFile: (path: string) => void;
    onCreateFileIn: (dirPath: string) => void;
    onRenamePath: (oldPath: string, newPath: string) => Promise<void>;
    onDeletePath: (path: string, isDir: boolean) => void;
  }

  let {
    node,
    depth,
    activePath,
    dirtyPaths,
    expandedDirs,
    onToggleDir,
    onOpenFile,
    onCreateFileIn,
    onRenamePath,
    onDeletePath,
  }: Props = $props();

  let renaming = $state(false);
  let renameValue = $state('');
  let renameInputEl: HTMLInputElement | undefined = $state();

  function startRename() {
    renaming = true;
    renameValue = node.name;
    queueMicrotask(() => {
      renameInputEl?.focus();
      const dot = renameValue.lastIndexOf('.');
      if (!node.isDir && dot > 0) {
        renameInputEl?.setSelectionRange(0, dot);
      } else {
        renameInputEl?.select();
      }
    });
  }

  async function submitRename() {
    const trimmed = renameValue.trim();
    renaming = false;
    if (!trimmed || trimmed === node.name || trimmed.includes('/') || trimmed.includes('\\')) {
      return;
    }
    const parent = node.path.includes('/') ? node.path.slice(0, node.path.lastIndexOf('/')) : '';
    const nextPath = parent ? `${parent}/${trimmed}` : trimmed;
    await onRenamePath(node.path, nextPath);
  }

  let isExpanded = $derived(node.isDir && expandedDirs.has(node.path));
  let isActive = $derived(!node.isDir && activePath === node.path);
  let isDirty = $derived(!node.isDir && dirtyPaths.has(node.path));

  function handleClick() {
    if (node.isDir) {
      onToggleDir(node.path);
    } else {
      onOpenFile(node.path);
    }
  }

  function fileBadge(ext?: string): { text: string; color: string } {
    switch (ext) {
      case '.md':
      case '.markdown':
      case '.mdx':
        return { text: 'MD', color: '#38bdf8' };
      case '.go':
        return { text: 'GO', color: '#22d3ee' };
      case '.ts':
      case '.tsx':
        return { text: 'TS', color: '#60a5fa' };
      case '.js':
      case '.jsx':
        return { text: 'JS', color: '#fbbf24' };
      case '.svelte':
        return { text: 'SV', color: '#fb923c' };
      case '.py':
        return { text: 'PY', color: '#a3e635' };
      case '.rs':
        return { text: 'RS', color: '#f97316' };
      case '.json':
      case '.yaml':
      case '.yml':
        return { text: '{}', color: '#c084fc' };
      case '.tex':
        return { text: 'TX', color: '#34d399' };
      default:
        return { text: '·', color: '#64748b' };
    }
  }

  let badge = $derived(fileBadge(node.extension));
</script>

<div class="tree-item-wrapper">
  <div
    class="tree-row"
    class:active={isActive}
    style={`padding-left: ${10 + depth * 14}px`}
    role="treeitem"
    aria-selected={isActive}
    aria-expanded={node.isDir ? isExpanded : undefined}
    tabindex="0"
    title={node.path}
    onclick={handleClick}
    onkeydown={(e) => {
      if (renaming) return;
      if (e.key === 'F2') {
        e.preventDefault();
        startRename();
        return;
      }
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        handleClick();
      }
    }}
  >
    {#if node.isDir}
      <span class="chevron" class:open={isExpanded}><Icon name="chevron-right" size={12} /></span>
      <span class="folder-icon"><Icon name={isExpanded ? 'folder-open' : 'folder'} size={14} /></span>
    {:else}
      <span class="chevron-spacer"></span>
      <span class="file-badge" style={`color: ${badge.color}`}>{badge.text}</span>
    {/if}

    {#if renaming}
      <input
        bind:this={renameInputEl}
        bind:value={renameValue}
        class="rename-input"
        onclick={(e) => e.stopPropagation()}
        onkeydown={(e) => {
          e.stopPropagation();
          if (e.key === 'Enter') {
            e.preventDefault();
            void submitRename();
          } else if (e.key === 'Escape') {
            e.preventDefault();
            renaming = false;
          }
        }}
        onblur={() => {
          if (renaming) void submitRename();
        }}
      />
    {:else}
      <span class="node-name">{node.name}</span>

      {#if isDirty}
        <span class="dirty-indicator" title="Unsaved changes">●</span>
      {/if}

      <span class="row-actions">
        {#if node.isDir}
          <button
            type="button"
            class="row-action-btn"
            title={`New file in ${node.name}`}
            aria-label={`New file in ${node.name}`}
            onclick={(e) => {
              e.stopPropagation();
              onCreateFileIn(node.path);
            }}
          >
            <Icon name="plus" size={12} />
          </button>
        {/if}
        <button
          type="button"
          class="row-action-btn"
          title={`Rename ${node.name} (F2)`}
          aria-label={`Rename ${node.name}`}
          onclick={(e) => {
            e.stopPropagation();
            startRename();
          }}
        >
          <Icon name="pencil" size={11} />
        </button>
        <button
          type="button"
          class="row-action-btn danger"
          title={`Delete ${node.name}`}
          aria-label={`Delete ${node.name}`}
          onclick={(e) => {
            e.stopPropagation();
            const kind = node.isDir ? 'folder and all its contents' : 'file';
            if (window.confirm(`Permanently delete ${kind} "${node.path}"?`)) {
              onDeletePath(node.path, node.isDir);
            }
          }}
        >
          <Icon name="trash" size={11} />
        </button>
      </span>
    {/if}
  </div>

  {#if node.isDir && isExpanded && node.children && node.children.length > 0}
    <div class="children" role="group">
      {#each node.children as child (child.path)}
        <FileTreeNode
          node={child}
          depth={depth + 1}
          {activePath}
          {dirtyPaths}
          {expandedDirs}
          {onToggleDir}
          {onOpenFile}
          {onCreateFileIn}
          {onRenamePath}
          {onDeletePath}
        />
      {/each}
    </div>
  {/if}
</div>

<style>
  .tree-row {
    display: flex;
    align-items: center;
    gap: 6px;
    height: 29px;
    padding-right: 8px;
    cursor: pointer;
    color: var(--text-secondary);
    font-size: 12.5px;
    border-radius: 6px;
    margin: 1px 6px;
    user-select: none;
    transition: background 90ms ease, color 90ms ease;
  }

  .tree-row:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .tree-row.active {
    background: var(--accent-soft);
    color: var(--text-heading);
    font-weight: 550;
  }

  .chevron {
    width: 14px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--text-muted);
    transition: transform 120ms ease;
    flex-shrink: 0;
  }

  .chevron.open {
    transform: rotate(90deg);
  }

  .chevron-spacer {
    width: 14px;
    flex-shrink: 0;
  }

  .folder-icon {
    display: inline-flex;
    color: var(--text-muted);
    flex-shrink: 0;
  }

  .tree-row:hover .folder-icon {
    color: var(--accent);
  }

  .file-badge {
    font-family: var(--font-mono);
    font-size: 9.5px;
    font-weight: 700;
    width: 18px;
    text-align: center;
    flex-shrink: 0;
  }

  .node-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .rename-input {
    flex: 1;
    min-width: 0;
    height: 21px;
    background: var(--bg-app);
    border: 1px solid var(--accent);
    border-radius: 3px;
    padding: 0 5px;
    font-size: 12px;
    color: var(--text-primary);
    outline: none;
  }

  .dirty-indicator {
    color: var(--dirty);
    font-size: 9px;
    flex-shrink: 0;
  }

  .row-actions {
    display: none;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }

  .tree-row:hover .row-actions {
    display: inline-flex;
  }

  .row-action-btn {
    background: transparent;
    border: none;
    color: var(--text-muted);
    width: 20px;
    height: 20px;
    border-radius: 4px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .row-action-btn:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }

  .row-action-btn.danger:hover {
    background: var(--danger-soft);
    color: var(--danger);
  }
</style>
