<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import * as api from './lib/api';
  import { FONT_PRESETS, THEME_PRESETS } from './lib/appearance';
  import type { CodeNote, CommandItem, FileNode, Snippet } from './lib/types';
  import { WorkspaceStore } from './stores/workspace.svelte';
  import Icon from './components/Icon.svelte';
  import Sidebar from './components/Sidebar.svelte';
  import TabBar from './components/TabBar.svelte';
  import StatusBar from './components/StatusBar.svelte';
  import PreviewPane from './preview/PreviewPane.svelte';
  import type EditorPaneType from './editor/EditorPane.svelte';

  // On-demand lazy components keep initial startup bundle small and fast to parse.
  let EditorPaneComp = $state<typeof EditorPaneType | null>(null);
  let GitPanelComp = $state<typeof import('./git/GitPanel.svelte').default | null>(null);
  let NotesPanelComp = $state<typeof import('./components/NotesPanel.svelte').default | null>(null);
  let SnippetsPanelComp = $state<typeof import('./components/SnippetsPanel.svelte').default | null>(null);
  let DiffViewerComp = $state<typeof import('./git/DiffViewer.svelte').default | null>(null);
  let CommandPaletteComp = $state<typeof import('./components/CommandPalette.svelte').default | null>(null);
  let ExportModalComp = $state<typeof import('./components/ExportModal.svelte').default | null>(null);
  let SettingsModalComp = $state<typeof import('./components/SettingsModal.svelte').default | null>(null);

  const store = new WorkspaceStore();
  const RAIL_WIDTH = 48;

  let editorPane: EditorPaneType | undefined = $state();
  let previewPane: PreviewPane | undefined = $state();
  let splitContainerEl: HTMLDivElement | undefined = $state();

  let draggingSidebar = $state(false);
  let draggingSplit = $state(false);
  let dragRafId: number | null = null;
  let pendingClientX = 0;

  function ensureEditorLoaded() {
    if (!EditorPaneComp) {
      void import('./editor/EditorPane.svelte').then((m) => (EditorPaneComp = m.default));
    }
  }

  $effect(() => {
    if (store.activeTab) ensureEditorLoaded();
    if (store.showSidebar && store.sidebarView === 'git' && !GitPanelComp) {
      void import('./git/GitPanel.svelte').then((m) => (GitPanelComp = m.default));
    }
    if (store.showSidebar && store.sidebarView === 'notes' && !NotesPanelComp) {
      void import('./components/NotesPanel.svelte').then((m) => (NotesPanelComp = m.default));
    }
    if (store.showSidebar && store.sidebarView === 'snippets' && !SnippetsPanelComp) {
      void import('./components/SnippetsPanel.svelte').then((m) => (SnippetsPanelComp = m.default));
    }
    if (store.activeDiff && !DiffViewerComp) {
      void import('./git/DiffViewer.svelte').then((m) => (DiffViewerComp = m.default));
    }
    if (store.paletteOpen && !CommandPaletteComp) {
      void import('./components/CommandPalette.svelte').then((m) => (CommandPaletteComp = m.default));
    }
    if (store.exportModalOpen && !ExportModalComp) {
      void import('./components/ExportModal.svelte').then((m) => (ExportModalComp = m.default));
    }
    if (store.settingsModalOpen && !SettingsModalComp) {
      void import('./components/SettingsModal.svelte').then((m) => (SettingsModalComp = m.default));
    }
  });

  let commands = $derived.by<CommandItem[]>(() => {
    if (!store.paletteOpen) return [];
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
      id: 'appearance.customize',
      category: 'Appearance',
      label: 'Customize Color Scheme & Writing Font...',
      shortcut: 'Ctrl+,',
      run: () => store.openSettingsModal('appearance'),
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

    // Quick keyboard switching for all curated themes and writing fonts.
    for (const theme of THEME_PRESETS) {
      base.push({
        id: `theme.${theme.id}`,
        category: 'Theme',
        label: `Color Scheme: ${theme.name}`,
        shortcut: theme.kind === 'light' ? 'Light' : 'Dark',
        run: () => store.updateAppearance({ themeId: theme.id }),
      });
    }
    for (const font of FONT_PRESETS) {
      base.push({
        id: `font.${font.id}`,
        category: 'Font',
        label: `Editor Font: ${font.name}`,
        shortcut: font.category,
        run: () => store.updateAppearance({ editorFont: font.id }),
      });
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
    if (!store.exportModalOpen || !tab) return '';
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
    } else if (e.key === ',') {
      e.preventDefault();
      store.openSettingsModal('appearance');
    } else if (e.key === '=' || e.key === '+') {
      e.preventDefault();
      store.adjustEditorFontSize(1);
    } else if (e.key === '-') {
      e.preventDefault();
      store.adjustEditorFontSize(-1);
    } else if (e.key === '0') {
      e.preventDefault();
      void store.updateAppearance({ editorFontSize: 14 });
      store.notify('Editor font size: 14px', 1400);
    } else if (key === 'w') {
      if (store.activeTabPath) {
        e.preventDefault();
        handleCloseTab(store.activeTabPath);
      }
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (!draggingSidebar && !draggingSplit) return;
    pendingClientX = e.clientX;
    if (dragRafId !== null) return;
    dragRafId = requestAnimationFrame(() => {
      dragRafId = null;
      if (draggingSidebar) {
        store.sidebarWidth = Math.max(220, Math.min(500, pendingClientX - RAIL_WIDTH));
      } else if (draggingSplit && splitContainerEl) {
        const rect = splitContainerEl.getBoundingClientRect();
        if (rect.width > 0) {
          const ratio = (pendingClientX - rect.left) / rect.width;
          store.editorSplitRatio = Math.max(0.22, Math.min(0.78, ratio));
        }
      }
    });
  }

  function stopDragging() {
    draggingSidebar = false;
    draggingSplit = false;
    if (dragRafId !== null) {
      cancelAnimationFrame(dragRafId);
      dragRafId = null;
    }
  }

  onMount(() => {
    void store.init();
    // Warm-prefetch CodeMirror editor chunk during browser idle time after first paint.
    if (typeof requestIdleCallback === 'function') {
      requestIdleCallback(() => ensureEditorLoaded(), { timeout: 1500 });
    } else {
      setTimeout(() => ensureEditorLoaded(), 400);
    }
    window.addEventListener('keydown', handleGlobalKeyDown);
    window.addEventListener('pointermove', handlePointerMove, { passive: true });
    window.addEventListener('pointerup', stopDragging);
  });

  onDestroy(() => {
    stopDragging();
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
          aria-label="Workspace Files"
          onclick={() => store.selectSidebarView('files')}
        >
          <Icon name="folder" size={18} />
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'git'}
          title="Git, Diff, Reviews & Team Workspace (Ctrl+Shift+G)"
          aria-label="Git and Reviews"
          onclick={() => store.selectSidebarView('git')}
        >
          <Icon name="git-branch" size={18} />
          {#if store.gitChangeCount > 0}
            <span class="rail-badge">{store.gitChangeCount > 99 ? '99' : store.gitChangeCount}</span>
          {/if}
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'notes'}
          title="Code Notes — SQLite FTS5 (Ctrl+Shift+N)"
          aria-label="Code Notes"
          onclick={() => store.selectSidebarView('notes')}
        >
          <Icon name="notes" size={18} />
        </button>

        <button
          type="button"
          class="rail-btn"
          class:active={store.showSidebar && store.sidebarView === 'snippets'}
          title="Snippets — YAML/MD Tab-Stops (Ctrl+Shift+K)"
          aria-label="Snippets"
          onclick={() => store.selectSidebarView('snippets')}
        >
          <Icon name="snippets" size={18} />
        </button>
      </div>

      <div class="rail-bottom">
        <button
          type="button"
          class="rail-btn"
          disabled={!store.activeTab}
          title="Export HTML / PDF (Ctrl+E)"
          aria-label="Export Document"
          onclick={() => store.openExportModal('html')}
        >
          <Icon name="export" size={18} />
        </button>

        <button
          type="button"
          class="rail-btn"
          title="Color Scheme & Writing Fonts (Ctrl+,)"
          aria-label="Appearance and Fonts"
          onclick={() => store.openSettingsModal('appearance')}
        >
          <Icon name="palette" size={18} />
        </button>

        <button
          type="button"
          class="rail-btn"
          title="Settings, License & Updates"
          aria-label="Settings"
          onclick={() => store.openSettingsModal('license')}
        >
          <Icon name="settings" size={18} />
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
          {#if GitPanelComp}
            <GitPanelComp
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
          {/if}
        {:else if store.sidebarView === 'notes'}
          {#if NotesPanelComp}
            <NotesPanelComp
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
          {/if}
        {:else}
          {#if SnippetsPanelComp}
            <SnippetsPanelComp
              snippets={store.snippets}
              hasWorkspace={Boolean(store.workspaceRoot)}
              hasActiveTab={Boolean(store.activeTab)}
              onInsertSnippet={handleInsertSnippet}
              onSaveSnippet={(s) => store.saveSnippet(s)}
              onDeleteSnippet={(id) => store.deleteSnippet(id)}
              onRefresh={() => store.refreshSnippets()}
            />
          {/if}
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

      {#if store.activeDiff && DiffViewerComp}
        <DiffViewerComp
          diff={store.activeDiff}
          isDarkTheme={store.isDarkTheme}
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
              {#if EditorPaneComp}
                <EditorPaneComp
                  bind:this={editorPane}
                  workspaceRoot={store.workspaceRoot}
                  filePath={store.activeTab.path}
                  content={store.activeTab.content}
                  revision={store.activeTabRevision}
                  snippets={store.snippets}
                  reviewComments={store.activeFileReviewComments}
                  formatting={store.teamConfig?.formatting}
                  isDarkTheme={store.isDarkTheme}
                  onChange={(val) => store.updateActiveContent(val)}
                  onCursorChange={(m) => (store.cursor = m)}
                  onSave={() => void store.saveTab()}
                  onUserScroll={handleEditorScroll}
                />
              {/if}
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
                  <Icon name="file-plus" size={14} />
                  <span>New Markdown Document</span>
                </button>
                <button
                  type="button"
                  class="action-btn"
                  onclick={() => void handleOpenWorkspace()}
                >
                  <Icon name="folder-open" size={14} />
                  <span>Open Workspace</span>
                </button>
                <button
                  type="button"
                  class="action-btn"
                  onclick={() => store.openSettingsModal('appearance')}
                >
                  <Icon name="palette" size={14} />
                  <span>Theme &amp; Fonts</span>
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
                <div><kbd>Ctrl+,</kbd> Color scheme &amp; font</div>
                <div><kbd>Ctrl+Shift+G</kbd> Git, Diff &amp; Reviews</div>
                <div><kbd>Ctrl+Shift+N</kbd> Code notes (FTS5)</div>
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
    appearance={store.appearance}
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

  {#if CommandPaletteComp}
    <CommandPaletteComp
      open={store.paletteOpen}
      mode={store.paletteMode}
      files={store.files}
      {commands}
      onClose={() => store.closePalette()}
      onOpenFile={(p) => void store.openFile(p)}
    />
  {/if}

  {#if ExportModalComp}
    <ExportModalComp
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
  {/if}

  {#if SettingsModalComp}
    <SettingsModalComp
      open={store.settingsModalOpen}
      initialTab={store.settingsInitialTab}
      appearance={store.appearance}
      licenseStatus={store.licenseStatus}
      appVersion={store.appVersion}
      onUpdateAppearance={(patch) => store.updateAppearance(patch)}
      onResetAppearance={() => store.resetAppearance()}
      onImportLicenseFile={() => store.importLicenseFile()}
      onInstallLicenseText={(raw) => store.installLicenseText(raw)}
      onRemoveLicense={() => store.removeLicense()}
      onCheckUpdates={(url) => store.checkForUpdates(url)}
      onDownloadUpdate={(url) => store.downloadVerifiedUpdate(url)}
      onLaunchUpdate={(filePath) => store.launchVerifiedUpdate(filePath)}
      onClose={() => (store.settingsModalOpen = false)}
    />
  {/if}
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
    width: 48px;
    flex-shrink: 0;
    background: var(--bg-rail);
    border-right: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    align-items: center;
    padding: 10px 0;
    user-select: none;
  }

  .rail-top,
  .rail-bottom {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    width: 100%;
  }

  .rail-btn {
    position: relative;
    width: 34px;
    height: 34px;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 9px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    color: var(--text-muted);
    transition: background 120ms ease, color 120ms ease, border-color 120ms ease;
  }

  .rail-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    color: var(--text-primary);
  }

  .rail-btn.active {
    background: var(--accent-soft);
    color: var(--accent);
    border-color: var(--accent-border);
  }

  .rail-btn.active::before {
    content: '';
    position: absolute;
    left: -7px;
    top: 7px;
    bottom: 7px;
    width: 3px;
    border-radius: 0 3px 3px 0;
    background: var(--accent);
  }

  .rail-btn:disabled {
    opacity: 0.32;
    cursor: not-allowed;
  }

  .rail-badge {
    position: absolute;
    top: -2px;
    right: -2px;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--text-on-accent);
    font-size: 9.5px;
    font-weight: 750;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
    box-shadow: 0 0 0 2px var(--bg-rail);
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
    background: var(--bg-editor);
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
    width: 1px;
    background: var(--border-subtle);
    cursor: col-resize;
    flex-shrink: 0;
    position: relative;
    transition: background 120ms ease;
    z-index: 4;
  }

  .v-resizer::after {
    content: '';
    position: absolute;
    inset: 0 -3px;
  }

  .v-resizer:hover {
    background: var(--accent);
  }

  .external-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 16px;
    background: var(--warning-soft);
    border-bottom: 1px solid var(--warning);
    color: var(--text-primary);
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
    border-radius: 6px;
    padding: 4px 10px;
    font-size: 11.5px;
    font-weight: 550;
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
    padding: 36px;
    overflow-y: auto;
    background: var(--bg-editor);
  }

  .welcome-card {
    max-width: 640px;
    width: 100%;
    padding: 36px 40px;
    border-radius: 16px;
    background: var(--bg-panel);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-card);
  }

  .brand-badge {
    display: inline-block;
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    color: var(--accent);
    background: var(--accent-soft);
    padding: 4px 10px;
    border-radius: 999px;
    margin-bottom: 16px;
  }

  .welcome-card h1 {
    margin: 0 0 10px 0;
    font-size: 24px;
    font-weight: 700;
    letter-spacing: -0.025em;
    color: var(--text-heading);
    line-height: 1.25;
  }

  .lead {
    margin: 0 0 24px 0;
    color: var(--text-secondary);
    line-height: 1.65;
    font-size: 13.5px;
  }

  .lead code {
    font-family: var(--font-mono);
    color: var(--accent);
    background: var(--accent-soft);
    padding: 1px 5px;
    border-radius: 4px;
    font-size: 12px;
  }

  .welcome-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 26px;
  }

  .action-btn {
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    padding: 8px 14px;
    font-size: 12.5px;
    font-weight: 550;
    color: var(--text-primary);
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    transition: border-color 120ms ease, background 120ms ease, transform 120ms ease;
  }

  .action-btn:hover {
    border-color: var(--accent);
    background: var(--bg-hover);
  }

  .action-btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--text-on-accent);
    font-weight: 600;
  }

  .action-btn.primary:hover {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .quick-docs {
    margin-bottom: 24px;
  }

  .section-title {
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-muted);
    margin-bottom: 10px;
    font-weight: 650;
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
    gap: 3px;
    padding: 9px 12px;
    background: var(--bg-editor);
    border: 1px solid var(--border-subtle);
    border-radius: 9px;
    cursor: pointer;
    text-align: left;
    transition: border-color 120ms ease, background 120ms ease;
  }

  .doc-chip:hover {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .doc-name {
    font-weight: 600;
    color: var(--text-heading);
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
    gap: 9px 16px;
    padding-top: 18px;
    border-top: 1px solid var(--border-subtle);
    color: var(--text-muted);
    font-size: 12px;
  }

  .shortcuts-grid kbd {
    font-family: var(--font-mono);
    font-size: 10.5px;
    padding: 2px 6px;
    margin-right: 6px;
    border-radius: 5px;
    background: var(--bg-input);
    border: 1px solid var(--border-subtle);
    color: var(--text-secondary);
  }
</style>
