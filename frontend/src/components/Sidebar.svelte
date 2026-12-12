<script lang="ts">
  import type { FileNode } from '../lib/types';
  import FileTreeNode from './FileTreeNode.svelte';

  interface Props {
    workspaceName: string;
    workspaceRoot: string;
    files: FileNode[];
    activePath: string | null;
    dirtyPaths: Set<string>;
    expandedDirs: Set<string>;
    onToggleDir: (path: string) => void;
    onOpenFile: (path: string) => void;
    onOpenWorkspace: () => void;
    onRefresh: () => void;
    onCreateFile: (relPath: string) => Promise<void>;
    onCreateFolder: (relPath: string) => Promise<void>;
    onRenamePath: (oldPath: string, newPath: string) => Promise<void>;
    onDeletePath: (path: string, isDir: boolean) => Promise<void>;
  }

  let {
    workspaceName,
    workspaceRoot,
    files,
    activePath,
    dirtyPaths,
    expandedDirs,
    onToggleDir,
    onOpenFile,
    onOpenWorkspace,
    onRefresh,
    onCreateFile,
    onCreateFolder,
    onRenamePath,
    onDeletePath,
  }: Props = $props();

  let filterText = $state('');
  let creatingMode = $state<'file' | 'folder' | null>(null);
  let creatingPrefix = $state('');
  let creatingValue = $state('');
  let createInputEl: HTMLInputElement | undefined = $state();

  function startCreate(mode: 'file' | 'folder', prefix = '') {
    creatingMode = mode;
    creatingPrefix = prefix;
    creatingValue = mode === 'file' ? 'untitled.md' : 'new-folder';
    queueMicrotask(() => {
      createInputEl?.focus();
      createInputEl?.select();
    });
  }

  async function submitCreate() {
    const trimmed = creatingValue.trim().replace(/^\/+/, '');
    if (!trimmed || !creatingMode) {
      creatingMode = null;
      return;
    }
    const relPath = creatingPrefix ? `${creatingPrefix}/${trimmed}` : trimmed;
    const mode = creatingMode;
    creatingMode = null;
    if (mode === 'file') {
      await onCreateFile(relPath);
    } else {
      await onCreateFolder(relPath);
    }
  }

  function filterNodes(nodes: FileNode[], query: string): FileNode[] {
    if (!query) return nodes;
    const lower = query.toLowerCase();
    const out: FileNode[] = [];
    for (const node of nodes) {
      if (node.isDir) {
        const matchedChildren = filterNodes(node.children ?? [], query);
        if (node.name.toLowerCase().includes(lower) || matchedChildren.length > 0) {
          out.push({ ...node, children: matchedChildren });
        }
      } else if (node.name.toLowerCase().includes(lower) || node.path.toLowerCase().includes(lower)) {
        out.push(node);
      }
    }
    return out;
  }

  let visibleFiles = $derived(filterNodes(files, filterText.trim()));
  let effectiveExpanded = $derived.by(() => {
    if (!filterText.trim()) return expandedDirs;
    const allDirs = new Set<string>(expandedDirs);
    const collect = (nodes: FileNode[]) => {
      for (const n of nodes) {
        if (n.isDir) {
          allDirs.add(n.path);
          if (n.children) collect(n.children);
        }
      }
    };
    collect(visibleFiles);
    return allDirs;
  });
</script>

<aside class="sidebar">
  <div class="sidebar-header">
    <div class="workspace-title" title={workspaceRoot || 'No workspace open'}>
      <span class="label">WORKSPACE</span>
      <span class="name">{workspaceName || 'None'}</span>
    </div>
    <div class="header-actions">
      <button
        type="button"
        class="icon-btn"
        title="New File"
        onclick={() => startCreate('file')}
      >
        +F
      </button>
      <button
        type="button"
        class="icon-btn"
        title="New Folder"
        onclick={() => startCreate('folder')}
      >
        +D
      </button>
      <button
        type="button"
        class="icon-btn"
        title="Refresh File Tree"
        onclick={onRefresh}
      >
        ↻
      </button>
      <button
        type="button"
        class="icon-btn"
        title="Open Workspace Folder"
        onclick={onOpenWorkspace}
      >
        📂
      </button>
    </div>
  </div>

  <div class="filter-box">
    <input
      type="text"
      class="filter-input"
      placeholder="Filter files..."
      bind:value={filterText}
    />
  </div>

  {#if creatingMode}
    <form
      class="create-form"
      onsubmit={(e) => {
        e.preventDefault();
        submitCreate();
      }}
    >
      <div class="create-label">
        New {creatingMode}{creatingPrefix ? ` in ${creatingPrefix}/` : ''}:
      </div>
      <input
        bind:this={createInputEl}
        bind:value={creatingValue}
        class="create-input"
        onkeydown={(e) => {
          if (e.key === 'Escape') creatingMode = null;
        }}
        onblur={() => (creatingMode = null)}
      />
    </form>
  {/if}

  <div class="tree-scroll" role="tree" aria-label="Workspace files">
    {#if visibleFiles.length === 0}
      <div class="empty-tree">
        {#if filterText.trim()}
          No matching files.
        {:else}
          Empty workspace. Create a Markdown file or open another folder.
        {/if}
      </div>
    {:else}
      {#each visibleFiles as node (node.path)}
        <FileTreeNode
          {node}
          depth={0}
          {activePath}
          {dirtyPaths}
          expandedDirs={effectiveExpanded}
          {onToggleDir}
          {onOpenFile}
          onCreateFileIn={(dir) => startCreate('file', dir)}
          {onRenamePath}
          onDeletePath={(path, isDir) => {
            void onDeletePath(path, isDir);
          }}
        />
      {/each}
    {/if}
  </div>
</aside>

<style>
  .sidebar {
    height: 100%;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
  }

  .sidebar-header {
    height: var(--topbar-height);
    padding: 0 10px 0 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-subtle);
    gap: 8px;
    flex-shrink: 0;
  }

  .workspace-title {
    display: flex;
    flex-direction: column;
    min-width: 0;
    line-height: 1.15;
  }

  .workspace-title .label {
    font-size: 9.5px;
    letter-spacing: 0.08em;
    color: var(--text-muted);
    font-weight: 600;
  }

  .workspace-title .name {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }

  .icon-btn {
    background: transparent;
    border: 1px solid transparent;
    color: var(--text-secondary);
    border-radius: 4px;
    padding: 3px 5px;
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    line-height: 1;
  }

  .icon-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .filter-box {
    padding: 8px 8px 4px 8px;
    flex-shrink: 0;
  }

  .filter-input {
    width: 100%;
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 5px;
    padding: 5px 8px;
    font-size: 12px;
    color: var(--text-primary);
    outline: none;
  }

  .filter-input:focus {
    border-color: var(--accent);
  }

  .create-form {
    padding: 6px 8px;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border-subtle);
  }

  .create-label {
    font-size: 11px;
    color: var(--text-muted);
    margin-bottom: 4px;
  }

  .create-input {
    width: 100%;
    background: var(--bg-app);
    border: 1px solid var(--accent);
    border-radius: 4px;
    padding: 4px 7px;
    font-size: 12px;
    outline: none;
  }

  .tree-scroll {
    flex: 1;
    overflow-y: auto;
    padding: 6px 0 16px 0;
  }

  .empty-tree {
    padding: 20px 14px;
    font-size: 12px;
    line-height: 1.5;
    color: var(--text-muted);
    text-align: center;
  }
</style>
