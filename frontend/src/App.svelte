<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import * as api from './lib/api';
  import type { CommandItem, FileNode } from './lib/types';
  import { WorkspaceStore } from './stores/workspace.svelte';
  import Sidebar from './components/Sidebar.svelte';
  import TabBar from './components/TabBar.svelte';
  import StatusBar from './components/StatusBar.svelte';
  import CommandPalette from './components/CommandPalette.svelte';
  import EditorPane from './editor/EditorPane.svelte';
  import PreviewPane from './preview/PreviewPane.svelte';

  const store = new WorkspaceStore();

  let editorPane: EditorPane | undefined = $state();
  let previewPane: PreviewPane | undefined = $state();
  let splitContainerEl: HTMLDivElement | undefined = $state();

  let draggingSidebar = $state(false);
  let draggingSplit = $state(false);

  let commands = $derived<CommandItem[]>([
    {
      id: 'file.save',
      category: 'File',
      label: 'Save Active File',
      shortcut: 'Ctrl+S',
      run: () => store.saveTab(),
    },
    {
      id: 'file.saveAll',
      category: 'File',
      label: 'Save All Open Files',
      shortcut: 'Ctrl+Shift+S',
      run: () => store.saveAll(),
    },
    {
      id: 'file.newMarkdown',
      category: 'File',
      label: 'New Markdown Document (untitled.md)',
      run: async () => {
        const suffix = Date.now().toString().slice(-4);
        await store.createFile(`note-${suffix}.md`);
      },
    },
    {
      id: 'workspace.open',
      category: 'Workspace',
      label: 'Open Workspace Folder...',
      run: () => store.openWorkspaceDialog(),
    },
    {
      id: 'workspace.refresh',
      category: 'Workspace',
      label: 'Refresh File Tree',
      run: () => store.refreshTree(),
    },
    {
      id: 'view.toggleSidebar',
      category: 'View',
      label: 'Toggle File Sidebar',
      shortcut: 'Ctrl+B',
      run: () => {
        store.showSidebar = !store.showSidebar;
      },
    },
    {
      id: 'view.togglePreview',
      category: 'View',
      label: 'Toggle Live Preview',
      shortcut: 'Ctrl+\\',
      run: () => {
        store.showPreview = !store.showPreview;
      },
    },
    {
      id: 'view.toggleScrollSync',
      category: 'View',
      label: 'Toggle Synchronized Scrolling',
      run: () => {
        store.scrollSyncEnabled = !store.scrollSyncEnabled;
      },
    },
    {
      id: 'tab.close',
      category: 'Tab',
      label: 'Close Active Tab',
      shortcut: 'Ctrl+W',
      run: () => {
        if (store.activeTabPath) handleCloseTab(store.activeTabPath);
      },
    },
  ]);

  let quickDocs = $derived.by(() => {
    const docs: FileNode[] = [];
    const walk = (nodes: FileNode[]) => {
      for (const n of nodes) {
        if (!n.isDir && (n.extension === '.md' || n.extension === '.markdown')) {
          docs.push(n);
          if (docs.length >= 6) return;
        }
      }
    };
    walk(store.files);
    return docs;
  });

  function handleCloseTab(path: string) {
    editorPane?.dropCachedTab(path);
    store.closeTab(path);
  }

  function handleEditorScroll(topLine: number, totalLines: number) {
    if (!store.scrollSyncEnabled || !store.showPreview) return;
    previewPane?.syncFromEditorLine(topLine, totalLines);
  }

  function handlePreviewScroll(fractionalLine: number) {
    if (!store.scrollSyncEnabled) return;
    editorPane?.scrollToLine(fractionalLine);
  }

  function handleGlobalKeyDown(e: KeyboardEvent) {
    const mod = e.ctrlKey || e.metaKey;
    if (!mod) return;

    const key = e.key.toLowerCase();
    if (key === 'p' && e.shiftKey) {
      e.preventDefault();
      store.openPalette('commands');
    } else if (key === 'p') {
      e.preventDefault();
      store.openPalette('files');
    } else if (key === 's' && e.shiftKey) {
      e.preventDefault();
      void store.saveAll();
    } else if (key === 's') {
      e.preventDefault();
      void store.saveTab();
    } else if (key === 'b') {
      e.preventDefault();
      store.showSidebar = !store.showSidebar;
    } else if (e.key === '\\') {
      e.preventDefault();
      store.showPreview = !store.showPreview;
    } else if (key === 'w') {
      if (store.activeTabPath) {
        e.preventDefault();
        handleCloseTab(store.activeTabPath);
      }
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (draggingSidebar) {
      store.sidebarWidth = Math.max(180, Math.min(440, e.clientX));
    } else if (draggingSplit && splitContainerEl) {
      const rect = splitContainerEl.getBoundingClientRect();
      if (rect.width > 0) {
        const ratio = (e.clientX - rect.left) / rect.width;
        store.editorSplitRatio = Math.max(0.22, Math.min(0.78, ratio));
      }
    }
  }

  function stopDragging() {
    draggingSidebar = false;
    draggingSplit = false;
  }

  onMount(() => {
    void store.init();
    window.addEventListener('keydown', handleGlobalKeyDown);
    window.addEventListener('pointermove', handlePointerMove);
    window.addEventListener('pointerup', stopDragging);
  });

  onDestroy(() => {
    store.destroy();
    window.removeEventListener('keydown', handleGlobalKeyDown);
    window.removeEventListener('pointermove', handlePointerMove);
    window.removeEventListener('pointerup', stopDragging);
  });
</script>

<div class="app-shell" class:resizing={draggingSidebar || draggingSplit}>
  <div class="workspace-body">
    {#if store.showSidebar}
      <div class="sidebar-col" style={`width: ${store.sidebarWidth}px`}>
        <Sidebar
          workspaceName={store.workspaceName}
          workspaceRoot={store.workspaceRoot}
          files={store.files}
          activePath={store.activeTabPath}
          dirtyPaths={store.dirtyPaths}
          expandedDirs={store.expandedDirs}
          onToggleDir={(p) => store.toggleDir(p)}
          onOpenFile={(p) => void store.openFile(p)}
          onOpenWorkspace={() => void store.openWorkspaceDialog()}
          onRefresh={() => void store.refreshTree()}
          onCreateFile={(p) => store.createFile(p)}
          onCreateFolder={(p) => store.createFolder(p)}
          onDeletePath={(p, isDir) => store.deletePath(p, isDir)}
        />
      </div>

      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <div
        class="v-resizer"
        role="separator"
        aria-orientation="vertical"
        onpointerdown={() => (draggingSidebar = true)}
      ></div>
    {/if}

    <main class="main-col">
      <TabBar
        tabs={store.tabs}
        activePath={store.activeTabPath}
        onSelect={(p) => (store.activeTabPath = p)}
        onClose={handleCloseTab}
        onSave={(p) => void store.saveTab(p)}
      />

      {#if store.activeTab?.externallyModified}
        <div class="external-banner">
          <span>
            <strong>{store.activeTab.name}</strong> changed on disk while you have unsaved edits.
          </span>
          <div class="banner-actions">
            <button
              type="button"
              class="banner-btn primary"
              onclick={() => store.activeTab && void store.reloadTabFromDisk(store.activeTab.path)}
            >
              Reload from disk
            </button>
            <button
              type="button"
              class="banner-btn"
              onclick={() => store.activeTab && store.dismissExternalChange(store.activeTab.path)}
            >
              Keep my edits
            </button>
          </div>
        </div>
      {/if}

      {#if store.activeTab}
        <div class="split-area" bind:this={splitContainerEl}>
          <section
            class="editor-col"
            style={store.showPreview ? `flex: 0 0 ${(store.editorSplitRatio * 100).toFixed(2)}%` : 'flex: 1 1 100%'}
          >
            <EditorPane
              bind:this={editorPane}
              filePath={store.activeTab.path}
              content={store.activeTab.content}
              revision={store.activeTabRevision}
              onChange={(val) => store.updateActiveContent(val)}
              onCursorChange={(m) => (store.cursor = m)}
              onSave={() => void store.saveTab()}
              onUserScroll={handleEditorScroll}
            />
          </section>

          {#if store.showPreview}
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <div
              class="v-resizer"
              role="separator"
              aria-orientation="vertical"
              onpointerdown={() => (draggingSplit = true)}
            ></div>

            <section class="preview-col">
              <PreviewPane
                bind:this={previewPane}
                filePath={store.activeTab.path}
                content={store.activeTab.content}
                totalLines={store.cursor.lineCount}
                renderDocument={api.renderDocument}
                onUserScroll={handlePreviewScroll}
              />
            </section>
          {/if}
        </div>
      {:else}
        <div class="welcome">
          <div class="welcome-card">
            <div class="brand-badge">TNotes · Milestone 1 MVP</div>
            <h1>Technical Documentation, Offline-First.</h1>
            <p class="lead">
              Markdown + KaTeX live preview powered by Goldmark, CodeMirror 6 (Lezer), and synchronized line scrolling.
            </p>

            <div class="welcome-actions">
              <button
                type="button"
                class="action-btn primary"
                onclick={() => {
                  const suffix = Date.now().toString().slice(-4);
                  void store.createFile(`doc-${suffix}.md`);
                }}
              >
                New Markdown Document
              </button>
              <button
                type="button"
                class="action-btn"
                onclick={() => void store.openWorkspaceDialog()}
              >
                Open Workspace Folder
              </button>
              <button
                type="button"
                class="action-btn"
                onclick={() => store.openPalette('files')}
              >
                Quick Open (Ctrl+P)
              </button>
            </div>

            {#if quickDocs.length > 0}
              <div class="quick-docs">
                <div class="section-title">Documents in {store.workspaceName}</div>
                <div class="doc-list">
                  {#each quickDocs as doc (doc.path)}
                    <button
                      type="button"
                      class="doc-chip"
                      onclick={() => void store.openFile(doc.path)}
                    >
                      <span class="doc-name">{doc.name}</span>
                      <span class="doc-path">{doc.path}</span>
                    </button>
                  {/each}
                </div>
              </div>
            {/if}

            <div class="shortcuts-grid">
              <div><kbd>Ctrl+P</kbd> Quick open file</div>
              <div><kbd>Ctrl+Shift+P</kbd> Command palette</div>
              <div><kbd>Ctrl+S</kbd> Save active file</div>
              <div><kbd>Ctrl+B</kbd> Toggle sidebar</div>
              <div><kbd>Ctrl+\</kbd> Toggle live preview</div>
              <div><kbd>Ctrl+W</kbd> Close active tab</div>
            </div>
          </div>
        </div>
      {/if}
    </main>
  </div>

  <StatusBar
    workspaceName={store.workspaceName}
    activeTab={store.activeTab}
    cursor={store.cursor}
    scrollSyncEnabled={store.scrollSyncEnabled}
    showPreview={store.showPreview}
    statusMessage={store.statusMessage}
    onToggleScrollSync={() => (store.scrollSyncEnabled = !store.scrollSyncEnabled)}
    onTogglePreview={() => (store.showPreview = !store.showPreview)}
    onOpenCommands={() => store.openPalette('commands')}
  />

  <CommandPalette
    open={store.paletteOpen}
    mode={store.paletteMode}
    files={store.files}
    {commands}
    onClose={() => store.closePalette()}
    onOpenFile={(p) => void store.openFile(p)}
  />
</div>

<style>
  .app-shell {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .app-shell.resizing {
    cursor: col-resize;
    user-select: none;
  }

  .workspace-body {
    flex: 1;
    display: flex;
    min-height: 0;
    min-width: 0;
  }

  .sidebar-col {
    flex-shrink: 0;
    height: 100%;
    min-width: 0;
  }

  .main-col {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }

  .split-area {
    flex: 1;
    display: flex;
    min-height: 0;
    min-width: 0;
  }

  .editor-col,
  .preview-col {
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .preview-col {
    flex: 1;
  }

  .v-resizer {
    width: 4px;
    background: var(--border-subtle);
    cursor: col-resize;
    flex-shrink: 0;
    transition: background 120ms ease;
  }

  .v-resizer:hover {
    background: var(--accent);
  }

  .external-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 14px;
    background: rgba(251, 146, 60, 0.12);
    border-bottom: 1px solid rgba(251, 146, 60, 0.35);
    color: #fed7aa;
    font-size: 12px;
    gap: 12px;
  }

  .banner-actions {
    display: flex;
    gap: 6px;
  }

  .banner-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    padding: 3px 9px;
    font-size: 11.5px;
    cursor: pointer;
  }

  .banner-btn.primary {
    border-color: var(--accent);
    color: var(--accent);
  }

  .welcome {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 32px;
    overflow-y: auto;
  }

  .welcome-card {
    max-width: 620px;
    width: 100%;
    padding: 34px 36px;
    border-radius: 14px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
  }

  .brand-badge {
    display: inline-block;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--accent);
    background: var(--accent-soft);
    padding: 3px 9px;
    border-radius: 999px;
    margin-bottom: 14px;
  }

  .welcome-card h1 {
    margin: 0 0 10px 0;
    font-size: 24px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: #f8fafc;
  }

  .lead {
    margin: 0 0 22px 0;
    color: var(--text-secondary);
    line-height: 1.6;
    font-size: 13.5px;
  }

  .welcome-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 24px;
  }

  .action-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 7px;
    padding: 8px 14px;
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
    transition: border-color 120ms ease, background 120ms ease;
  }

  .action-btn:hover {
    border-color: var(--accent);
    background: #22293a;
  }

  .action-btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: #082f49;
    font-weight: 600;
  }

  .action-btn.primary:hover {
    background: #7dd3fc;
  }

  .quick-docs {
    margin-bottom: 22px;
  }

  .section-title {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-muted);
    margin-bottom: 8px;
    font-weight: 600;
  }

  .doc-list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
    gap: 8px;
  }

  .doc-chip {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    padding: 8px 10px;
    background: var(--bg-app);
    border: 1px solid var(--border-subtle);
    border-radius: 7px;
    cursor: pointer;
    text-align: left;
  }

  .doc-chip:hover {
    border-color: var(--accent);
  }

  .doc-name {
    font-weight: 600;
    color: var(--text-primary);
    font-size: 12.5px;
  }

  .doc-path {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--text-muted);
  }

  .shortcuts-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 16px;
    padding-top: 16px;
    border-top: 1px solid var(--border-subtle);
    color: var(--text-muted);
    font-size: 12px;
  }

  .shortcuts-grid kbd {
    font-family: var(--font-mono);
    font-size: 11px;
    padding: 1px 6px;
    margin-right: 6px;
    border-radius: 4px;
    background: var(--bg-app);
    border: 1px solid var(--border-strong);
    color: var(--text-secondary);
  }
</style>
