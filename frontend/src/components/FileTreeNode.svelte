<script lang="ts">
  import type { FileNode } from '../lib/types';
  import FileTreeNode from './FileTreeNode.svelte';

  interface Props {
    node: FileNode;
    depth: number;
    activePath: string | null;
    dirtyPaths: Set<string>;
    expandedDirs: Set<string>;
    onToggleDir: (path: string) => void;
    onOpenFile: (path: string) => void;
    onCreateFileIn: (dirPath: string) => void;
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
    onDeletePath,
  }: Props = $props();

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
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        handleClick();
      }
    }}
  >
    {#if node.isDir}
      <span class="chevron" class:open={isExpanded}>▸</span>
      <span class="folder-icon">{isExpanded ? '📂' : '📁'}</span>
    {:else}
      <span class="chevron-spacer"></span>
      <span class="file-badge" style={`color: ${badge.color}`}>{badge.text}</span>
    {/if}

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
          onclick={(e) => {
            e.stopPropagation();
            onCreateFileIn(node.path);
          }}
        >
          +
        </button>
      {/if}
      <button
        type="button"
        class="row-action-btn danger"
        title={`Delete ${node.name}`}
        onclick={(e) => {
          e.stopPropagation();
          onDeletePath(node.path, node.isDir);
        }}
      >
        ×
      </button>
    </span>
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
    height: 27px;
    padding-right: 8px;
    cursor: pointer;
    color: var(--text-secondary);
    font-size: 12.5px;
    border-radius: 4px;
    margin: 0 4px;
    user-select: none;
    transition: background 90ms ease, color 90ms ease;
  }

  .tree-row:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .tree-row.active {
    background: var(--bg-active);
    color: #f8fafc;
  }

  .chevron {
    width: 12px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 10px;
    color: var(--text-muted);
    transition: transform 120ms ease;
    flex-shrink: 0;
  }

  .chevron.open {
    transform: rotate(90deg);
  }

  .chevron-spacer {
    width: 12px;
    flex-shrink: 0;
  }

  .folder-icon {
    font-size: 12px;
    line-height: 1;
    flex-shrink: 0;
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
    width: 18px;
    height: 18px;
    border-radius: 3px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    font-size: 13px;
    line-height: 1;
  }

  .row-action-btn:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }

  .row-action-btn.danger:hover {
    background: rgba(248, 113, 113, 0.18);
    color: var(--danger);
  }
</style>
