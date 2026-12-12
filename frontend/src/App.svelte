<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import * as api from './lib/api';
  import type { CodeNote, CommandItem, FileNode, Snippet } from './lib/types';
  import { WorkspaceStore } from './stores/workspace.svelte';
  import Sidebar from './components/Sidebar.svelte';
  import NotesPanel from './components/NotesPanel.svelte';
  import SnippetsPanel from './components/SnippetsPanel.svelte';
  import ExportModal from './components/ExportModal.svelte';
  import SettingsModal from './components/SettingsModal.svelte';
  import TabBar from './components/TabBar.svelte';
  import StatusBar from './components/StatusBar.svelte';
  import CommandPalette from './components/CommandPalette.svelte';
  import EditorPane from './editor/EditorPane.svelte';
  import PreviewPane from './preview/PreviewPane.svelte';
  import GitPanel from './git/GitPanel.svelte';
  import DiffViewer from './git/DiffViewer.svelte';

  const store = new WorkspaceStore();
  const RAIL_WIDTH = 44;

  let editorPane: EditorPane | undefined = $state();
  let previewPane: PreviewPane | undefined = $state();
  let splitContainerEl: HTMLDivElement | undefined = $state();

  let draggingSidebar = $state(false);
  let draggingSplit = $state(false);

  let commands = $derived.by<CommandItem[]>(() => {
    const base: CommandItem[] = [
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
      label: 'New Markdown Document',
      run: async () => {
        const suffix = Date.now().toString().slice(-4);
        await store.createFile(`note-${suffix}.md`);
      },
    },
    {
      id: 'git.diffActive',
      category: 'Git',
      label: 'Diff Active File (Side-by-Side)',
      run: async () => {
        if (!store.activeTabPath) {
          store.notify('Open a file first to inspect its Git diff.');
          return;
        }
        await store.openDiff(store.activeTabPath, false);
      },
    },
    {
      id: 'git.pull',
      category: 'Git',
      label: 'Pull from Remote',
      run: () => store.gitPull(),
    },
    {
      id: 'git.push',
      category: 'Git',
      label: 'Push to Remote',
      run: () => store.gitPush(),
    },
    {
      id: 'git.stageAll',
      category: 'Git',
      label: 'Stage All Changes',
      run: () => store.stageAll(),
    },
    {
      id: 'team.init',
      category: 'Team',
      label: 'Initialize Shared .doceditor/ Workspace',
      run: () => store.initTeamWorkspace(store.workspaceName || 'Team Docs'),
    },
    {
      id: 'export.html',
      category: 'Export',
      label: 'Export Active Document as Standalone HTML...',
      shortcut: 'Ctrl+E',
      run: () => store.openExportModal('html'),
    },
    {
      id: 'export.pdf',
      category: 'Export',
      label: 'Export Active Document as PDF (Headless Edge)...',
      run: () => store.openExportModal('pdf'),
    },
    {
      id: 'license.manage',
      category: 'Enterprise',
      label: 'Manage Offline Ed25519 License...',
      run: () => store.openSettingsModal('license'),
    },
    {
      id: 'updater.check',
      category: 'Release',
      label: 'Check for TNotes Updates (SHA-256 Verified)...',
      run: () => store.openSettingsModal('updates'),
    },
    {
      id: 'workspace.open',
      category: 'Workspace',
      label: 'Open Workspace Folder...',
      run: () => handleOpenWorkspace(),
    },
    {
      id: 'workspace.refresh',
      category: 'Workspace',
      label: 'Refresh File Tree, Git & Snippets',
      run: async () => {
        await Promise.all([
          store.refreshTree(),
          store.refreshSnippets(),
          store.refreshGit(),
          store.refreshTeamConfig(),
        ]);
      },
    },
    {
      id: 'panel.files',
      category: 'Panel',
      label: 'Show Files Explorer',
      shortcut: 'Ctrl+Shift+E',
      run: () => {
        store.sidebarView = 'files';
        store.showSidebar = true;
      },
    },
    {
      id: 'panel.git',
      category: 'Panel',
      label: 'Show Git, Reviews & Team Panel',
      shortcut: 'Ctrl+Shift+G',
      run: () => {
        store.sidebarView = 'git';
        store.showSidebar = true;
        void store.refreshGit();
      },
    },
    {
      id: 'panel.notes',
      category: 'Panel',
      label: 'Show Code Notes Panel (SQLite FTS5)',
      shortcut: 'Ctrl+Shift+N',
      run: () => {
        store.sidebarView = 'notes';
        store.showSidebar = true;
      },
    },
    {
      id: 'panel.snippets',
      category: 'Panel',
      label: 'Show Snippets Panel (YAML / MD)',
      shortcut: 'Ctrl+Shift+K',
      run: () => {
        store.sidebarView = 'snippets';
        store.showSidebar = true;
      },
    },
    {
      id: 'view.toggleSidebar',
      category: 'View',
      label: 'Toggle Left Sidebar',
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
    ];

    // GAP-01.2: Keyboard-first Snippet insertion & Git Branch switching inside Command Palette.
    for (const snip of store.snippets) {
      base.push({
        id: `snippet.${snip.scope}.${snip.language}.${snip.trigger}.${snip.id}`,
        category: 'Snippet',
        label: `Insert ${snip.trigger} — ${snip.title}`,
        shortcut: snip.language || 'any',
        run: () => handleInsertSnippet(snip),
      });
    }
    if (store.gitSummary.isRepo) {
      for (const b of store.gitBranches) {
        if (!b.current) {
          base.push({
            id: `git.checkout.${b.name}`,
            category: 'Branch',
            label: `Checkout Branch: ${b.name}`,
            run: () => store.checkoutBranch(b.name),
          });
        }
      }
    }

    return base;
  });

  let quickDocs = $derived.by(() => {
    const docs: FileNode[] = [];
    const walk = (nodes: FileNode[]) => {
      for (const n of nodes) {
        if (docs.length >= 6) return;
        if (n.isDir) {
          if (n.children) walk(n.children);
        } else if (n.extension === '.md' || n.extension === '.markdown') {
          docs.push(n);
        }
      }
    };
    walk(store.files);
    return docs;
  });

  let activeDocumentTitle = $derived.by(() => {
    const tab = store.activeTab;
    if (!tab) return '';
    const match = /^#\s+(.+)$/m.exec(tab.content);
    if (match?.[1]) return match[1].trim();
    return tab.name.replace(/\.[^.]+$/, '');
  });

  function handleCloseTab(path: string) {
    const tab = store.tabs.find((t) => t.path === path);
    if (tab?.dirty) {
      const discard = window.confirm(`"${tab.name}" has unsaved changes. Close tab and discard edits?`);
      if (!discard) return;
    }
    editorPane?.dropCachedTab(path);
    store.closeTab(path);
  }

  async function handleOpenWorkspace() {
    const switched = await store.openWorkspaceDialog();
    if (switched) {
      editorPane?.clearWorkspaceCache();
    }
  }

  async function handleRenamePath(oldPath: string, newPath: string) {
    const ok = await store.renamePath(oldPath, newPath);
    if (ok) {
      editorPane?.renameCachedTab(oldPath, newPath);
    }
  }

  async function handleDeletePath(path: string, isDir: boolean) {
    const ok = await store.deletePath(path, isDir);
    if (ok) {
      editorPane?.dropCachedTab(path);
    }
  }

  async function handleOpenFileAtLine(path: string, line: number) {
    await store.openFile(path);
    setTimeout(() => {
      editorPane?.jumpToLine(line);
    }, 30);
  }

  function handleInsertSnippet(snippet: Snippet) {
    if (!store.activeTab || !editorPane) {
      store.notify('Open a document first to insert a snippet.');
      return;
    }
    editorPane.insertSnippet(snippet);
    store.notify(`Inserted snippet ${snippet.trigger} — press Tab to navigate stops`, 2200);
  }

  function handleInsertNote(note: CodeNote) {
    const tab = store.activeTab;
    if (!tab || !editorPane) {
      store.notify('Open a document first to insert a code note.');
      return;
    }
    const isMarkdown =
      tab.extension === '.md' || tab.extension === '.markdown' || tab.extension === '.mdx' || tab.extension === '';
    const lang = note.language && note.language !== 'text' ? note.language : '';
    const payload = isMarkdown ? `\n\`\`\`${lang}\n${note.code}\n\`\`\`\n` : `${note.code}\n`;
    editorPane.insertText(payload);
    store.notify(`Inserted "${note.title}"`, 1800);
  }

  async function handleCopyNote(note: CodeNote) {
    try {
      await navigator.clipboard.writeText(note.code);
      store.notify(`Copied "${note.title}" to clipboard`, 1800);
    } catch {
      store.notify('Clipboard write unavailable in this context');
    }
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
    if (
      e.key === 'Escape' &&
      store.activeDiff &&
      !store.paletteOpen &&
      !store.exportModalOpen &&
      !store.settingsModalOpen
    ) {
      e.preventDefault();
      store.closeDiff();
      return;
    }

    // Never hijack AltGr (Ctrl+Alt on Windows European/German keyboards, e.g. AltGr+ß='\', AltGr+E='€') (BUG-01).
    if (e.altKey || e.getModifierState?.('AltGraph')) return;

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
    } else if (key === 'e' && e.shiftKey) {
      e.preventDefault();
      store.selectSidebarView('files');
    } else if (key === 'g' && e.shiftKey) {
      e.preventDefault();
      store.selectSidebarView('git');
    } else if (key === 'n' && e.shiftKey) {
      e.preventDefault();
      store.selectSidebarView('notes');
    } else if (key === 'k' && e.shiftKey) {
      e.preventDefault();
      store.selectSidebarView('snippets');
    } else if (key === 'e') {
      e.preventDefault();
      store.openExportModal('html');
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
      store.sidebarWidth = Math.max(220, Math.min(500, e.clientX - RAIL_WIDTH));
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
    <nav class="activity-rail" aria-label="Primary panels">
      <div class="rail-top">
        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'files'}
          title="Workspace Files (Ctrl+Shift+E)"
          onclick={() => store.selectSidebarView('files')}
        >
          <span class="rail-glyph">📁</span>
          <span class="rail-label">Files</span>
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'git'}
          title="Git, Diff, Reviews & Team Workspace (Ctrl+Shift+G)"
          onclick={() => store.selectSidebarView('git')}
        >
          <span class="rail-glyph">⎇</span>
          <span class="rail-label">Git</span>
          {#if store.gitChangeCount > 0}
            <span class="rail-badge">{store.gitChangeCount > 99 ? '99' : store.gitChangeCount}</span>
          {/if}
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'notes'}
          title="Code Notes — SQLite FTS5 (Ctrl+Shift+N)"
          onclick={() => store.selectSidebarView('notes')}
        >
          <span class="rail-glyph">📝</span>
          <span class="rail-label">Notes</span>
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'snippets'}
          title="Snippets — YAML/MD Tab-Stops (Ctrl+Shift+K)"
          onclick={() => store.selectSidebarView('snippets')}
        >
          <span class="rail-glyph">⚡</span>
          <span class="rail-label">Snip</span>
        </button>
      </div>

      <div class="rail-bottom">
        <button
          type="button"
          class="rail-btn"
          disabled={!store.activeTab}
          title="Export HTML / PDF (Ctrl+E)"
          onclick={() => store.openExportModal('html')}
        >
          <span class="rail-glyph">⇪</span>
          <span class="rail-label">Export</span>
        </button>

        <button
          type="button"
          class="rail-btn"
          title="Enterprise License & Auto-Updater"
          onclick={() => store.openSettingsModal('license')}
        >
          <span class="rail-glyph">⚙</span>
          <span class="rail-label">Lic/Upd</span>
        </button>
      </div>
    </nav>

    {#if store.showSidebar}
      <div class="sidebar-col" style={`width: ${store.sidebarWidth}px`}>
        {#if store.sidebarView === 'files'}
          <Sidebar
            workspaceName={store.workspaceName}
            workspaceRoot={store.workspaceRoot}
            files={store.files}
            activePath={store.activeTabPath}
            dirtyPaths={store.dirtyPaths}
            expandedDirs={store.expandedDirs}
            onToggleDir={(p) => store.toggleDir(p)}
            onOpenFile={(p) => void store.openFile(p)}
            onOpenWorkspace={() => void handleOpenWorkspace()}
            onRefresh={() => void store.refreshTree()}
            onCreateFile={(p) => store.createFile(p)}
            onCreateFolder={(p) => store.createFolder(p)}
            onRenamePath={handleRenamePath}
            onDeletePath={handleDeletePath}
          />
        {:else if store.sidebarView === 'git'}
          <GitPanel
            summary={store.gitSummary}
            branches={store.gitBranches}
            commits={store.gitCommits}
            busy={store.gitBusy}
            teamConfig={store.teamConfig}
            reviewRemote={store.reviewRemote}
            pullRequests={store.pullRequests}
            activePR={store.activePR}
            reviewComments={store.reviewComments}
            reviewsLoading={store.reviewsLoading}
            activeFilePath={store.activeTabPath}
            activeCursorLine={store.cursor.line}
            onRefreshGit={() => store.refreshGit()}
            onStageFile={(p) => store.stageFile(p)}
            onStageAll={() => store.stageAll()}
            onUnstageFile={(p) => store.unstageFile(p)}
            onUnstageAll={() => store.unstageAll()}
            onDiscardFile={(p) => store.discardFile(p)}
            onCommit={(m) => store.commitStaged(m)}
            onPull={() => store.gitPull()}
            onPush={() => store.gitPush()}
            onCreateBranch={(n, c) => store.createBranch(n, c)}
            onCheckoutBranch={(n) => store.checkoutBranch(n)}
            onOpenDiff={(p, s) => store.openDiff(p, s)}
            onOpenFileAtLine={handleOpenFileAtLine}
            onInitTeamWorkspace={(name) => store.initTeamWorkspace(name)}
            onSaveTeamConfig={(cfg) => store.saveTeamConfig(cfg)}
            onSaveReviewToken={(h, t) => store.saveReviewToken(h, t)}
            onLoadPRs={(st) => store.loadPullRequests(st)}
            onCreatePR={(req) => store.createPullRequest(req)}
            onSelectPR={(pr) => store.selectPullRequest(pr)}
            onAddReviewComment={(num, path, line, body) => store.addReviewComment(num, path, line, body)}
          />
        {:else if store.sidebarView === 'notes'}
          <NotesPanel
            notes={store.codeNotes}
            tags={store.codeNoteTags}
            hasActiveTab={Boolean(store.activeTab)}
            onSearch={(q, tag, lang) => store.searchCodeNotes(q, tag, lang)}
            onSaveNote={(note) => store.saveCodeNote(note)}
            onDeleteNote={(id) => store.deleteCodeNote(id)}
            onTogglePin={(id) => store.togglePinCodeNote(id)}
            onInsertNote={handleInsertNote}
            onCopyNote={(n) => void handleCopyNote(n)}
          />
        {:else}
          <SnippetsPanel
            snippets={store.snippets}
            hasWorkspace={Boolean(store.workspaceRoot)}
            hasActiveTab={Boolean(store.activeTab)}
            onInsertSnippet={handleInsertSnippet}
            onSaveSnippet={(s) => store.saveSnippet(s)}
            onDeleteSnippet={(id) => store.deleteSnippet(id)}
            onRefresh={() => store.refreshSnippets()}
          />
        {/if}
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
        onSelect={(p) => {
          store.closeDiff();
          store.activeTabPath = p;
        }}
        onClose={handleCloseTab}
        onSave={(p) => void store.saveTab(p)}
      />

      {#if store.activeDiff}
        <DiffViewer
          diff={store.activeDiff}
          onSwitchMode={(staged) => store.activeDiff && void store.openDiff(store.activeDiff.path, staged)}
          onStageToggle={() => {
            if (!store.activeDiff) return;
            if (store.activeDiff.staged) {
              void store.unstageFile(store.activeDiff.path);
            } else {
              void store.stageFile(store.activeDiff.path);
            }
          }}
          onOpenInEditor={() => {
            if (!store.activeDiff) return;
            const wsPath = store.resolveWorkspacePathForGitFile(store.activeDiff.path);
            store.closeDiff();
            void store.openFile(wsPath);
          }}
          onClose={() => store.closeDiff()}
        />
      {/if}

      <!-- Keep EditorPane mounted while DiffViewer is open so CodeMirror undo/redo history is preserved (OPT-03) -->
      <div class="editor-workspace-layer" class:hidden={Boolean(store.activeDiff)}>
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
                workspaceRoot={store.workspaceRoot}
                filePath={store.activeTab.path}
                content={store.activeTab.content}
                revision={store.activeTabRevision}
                snippets={store.snippets}
                reviewComments={store.activeFileReviewComments}
                formatting={store.teamConfig?.formatting}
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
                  onOpenRelativeLink={(relPath) => void store.openFile(relPath)}
                  onOpenExternalURL={(url) => void store.openExternalURL(url)}
                />
              </section>
            {/if}
          </div>
        {:else}
          <div class="welcome">
            <div class="welcome-card">
              <div class="brand-badge">TNotes v{store.appVersion.version} · Enterprise Ready</div>
              <h1>Technical Documentation, Git-Native &amp; Offline-First.</h1>
              <p class="lead">
                Markdown + KaTeX live preview, CodeMirror 6 Tab-stop snippets, SQLite FTS5 code notes, side-by-side Git diffs, shared <code>.doceditor/</code> team workspaces, and GitHub/GitLab inline reviews.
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
                  onclick={() => void handleOpenWorkspace()}
                >
                  Open Workspace Folder
                </button>
                <button
                  type="button"
                  class="action-btn"
                  onclick={() => store.selectSidebarView('git')}
                >
                  Git &amp; Reviews (Ctrl+Shift+G)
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
                <div><kbd>Ctrl+Shift+G</kbd> Git, Diff &amp; Reviews</div>
                <div><kbd>Ctrl+Shift+N</kbd> Code notes (FTS5)</div>
                <div><kbd>Ctrl+Shift+K</kbd> Snippets (YAML/MD)</div>
                <div><kbd>Ctrl+E</kbd> Export HTML / PDF</div>
              </div>
            </div>
          </div>
        {/if}
      </div>
    </main>
  </div>

  <StatusBar
    workspaceName={store.workspaceName}
    gitSummary={store.gitSummary}
    activePR={store.activePR}
    activeFileCommentCount={store.activeFileReviewComments.length}
    licenseStatus={store.licenseStatus}
    appVersion={store.appVersion.version}
    activeTab={store.activeTab}
    cursor={store.cursor}
    scrollSyncEnabled={store.scrollSyncEnabled}
    showPreview={store.showPreview}
    statusMessage={store.statusMessage}
    onOpenGit={() => {
      store.sidebarView = 'git';
      store.showSidebar = true;
      void store.refreshGit();
    }}
    onOpenSettings={(tab) => store.openSettingsModal(tab)}
    onToggleScrollSync={() => (store.scrollSyncEnabled = !store.scrollSyncEnabled)}
    onTogglePreview={() => (store.showPreview = !store.showPreview)}
    onOpenExport={() => store.openExportModal('html')}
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

  <ExportModal
    open={store.exportModalOpen}
    initialFormat={store.exportInitialFormat}
    defaultFileName={store.activeTab?.name ?? 'document.md'}
    defaultTitle={activeDocumentTitle}
    browserStatus={store.pdfBrowser}
    teamConfig={store.teamConfig}
    onDetectBrowser={(override) => store.detectPDFBrowser(override)}
    onExportHTML={(opts) => store.exportActiveToHTML(opts)}
    onExportPDF={(opts) => store.exportActiveToPDF(opts)}
    onClose={() => (store.exportModalOpen = false)}
  />

  <SettingsModal
    open={store.settingsModalOpen}
    initialTab={store.settingsInitialTab}
    licenseStatus={store.licenseStatus}
    appVersion={store.appVersion}
    onImportLicenseFile={() => store.importLicenseFile()}
    onInstallLicenseText={(raw) => store.installLicenseText(raw)}
    onRemoveLicense={() => store.removeLicense()}
    onCheckUpdates={(url) => store.checkForUpdates(url)}
    onDownloadUpdate={(url) => store.downloadVerifiedUpdate(url)}
    onLaunchUpdate={(filePath) => store.launchVerifiedUpdate(filePath)}
    onClose={() => (store.settingsModalOpen = false)}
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

  .editor-workspace-layer {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
    min-width: 0;
  }

  .editor-workspace-layer.hidden {
    display: none;
  }

  .activity-rail {
    width: 44px;
    flex-shrink: 0;
    background: #0d1017;
    border-right: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 6px 4px;
    user-select: none;
  }

  .rail-top,
  .rail-bottom {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .rail-btn {
    position: relative;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 6px;
    padding: 6px 2px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    cursor: pointer;
    color: var(--text-muted);
    transition: background 100ms ease, color 100ms ease;
  }

  .rail-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .rail-btn.active {
    background: var(--bg-active);
    color: var(--accent);
    border-color: rgba(56, 189, 248, 0.28);
  }

  .rail-btn:disabled {
    opacity: 0.35;
    cursor: not-allowed;
  }

  .rail-glyph {
    font-size: 14px;
    line-height: 1;
  }

  .rail-label {
    font-size: 9px;
    font-weight: 600;
    letter-spacing: 0.02em;
  }

  .rail-badge {
    position: absolute;
    top: 2px;
    right: 2px;
    min-width: 15px;
    height: 15px;
    padding: 0 3px;
    border-radius: 999px;
    background: var(--accent);
    color: #082f49;
    font-size: 9px;
    font-weight: 800;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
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

  .lead code {
    font-family: var(--font-mono);
    color: var(--accent);
    font-size: 12px;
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
