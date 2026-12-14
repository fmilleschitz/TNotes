import * as api from '../lib/api';
import {
  applyAppearanceToDocument,
  DEFAULT_APPEARANCE,
  getThemePreset,
  loadCachedAppearance,
  normalizeAppearance,
  saveCachedAppearance,
  type AppearanceSettings,
} from '../lib/appearance';
import type {
  AppVersionInfo,
  BrowserStatus,
  CodeNote,
  CreatePRRequest,
  CursorMetrics,
  FileChangeEvent,
  FileNode,
  GitBranchInfo,
  GitCommitInfo,
  GitFileDiff,
  GitRepoSummary,
  HTMLOptions,
  LicenseStatus,
  OpenTab,
  PDFOptions,
  PaletteMode,
  PullRequest,
  ReviewComment,
  ReviewRemoteInfo,
  SidebarView,
  Snippet,
  TagCount,
  TeamConfig,
  UpdateCheckResult,
  UpdateDownloadResult,
} from '../lib/types';

export class WorkspaceStore {
  workspaceRoot = $state('');
  workspaceName = $state('');
  files = $state<FileNode[]>([]);
  expandedDirs = $state<Set<string>>(new Set());

  tabs = $state<OpenTab[]>([]);
  activeTabPath = $state<string | null>(null);
  tabRevisions = $state<Record<string, number>>({});

  // Milestone 2: Snippets (YAML/MD), Code Notes (SQLite FTS5), Export
  snippets = $state<Snippet[]>([]);
  codeNotes = $state<CodeNote[]>([]);
  codeNoteTags = $state<TagCount[]>([]);
  pdfBrowser = $state<BrowserStatus | null>(null);

  // Milestone 3: Git Core, Side-by-Side Diff, Team Workspaces (.doceditor/), PR/MR Reviews
  gitSummary = $state<GitRepoSummary>({
    gitAvailable: true,
    isRepo: false,
    root: '',
    branch: '',
    ahead: 0,
    behind: 0,
    detached: false,
    files: [],
    clean: true,
  });
  gitBranches = $state<GitBranchInfo[]>([]);
  gitCommits = $state<GitCommitInfo[]>([]);
  activeDiff = $state<GitFileDiff | null>(null);
  gitBusy = $state(false);

  teamConfig = $state<TeamConfig | null>(null);

  reviewRemote = $state<ReviewRemoteInfo | null>(null);
  pullRequests = $state<PullRequest[]>([]);
  activePR = $state<PullRequest | null>(null);
  reviewComments = $state<ReviewComment[]>([]);
  reviewsLoading = $state(false);

  showSidebar = $state(true);
  sidebarView = $state<SidebarView>('files');
  showPreview = $state(true);
  scrollSyncEnabled = $state(true);
  sidebarWidth = $state(280);
  editorSplitRatio = $state(0.5);

  paletteOpen = $state(false);
  paletteMode = $state<PaletteMode>('files');

  exportModalOpen = $state(false);
  exportInitialFormat = $state<'html' | 'pdf'>('html');

  // Milestone 4: Offline Ed25519 License & SHA-256 Auto-Updater
  licenseStatus = $state<LicenseStatus>({
    valid: false,
    mode: 'community',
    daysRemaining: 0,
    features: [],
  });
  appVersion = $state<AppVersionInfo>({
    version: '0.4.0',
    platform: '',
    defaultManifestUrl: '',
  });
  settingsModalOpen = $state(false);
  settingsInitialTab = $state<'appearance' | 'license' | 'updates'>('appearance');
  appearance = $state<AppearanceSettings>(loadCachedAppearance());

  isDarkTheme = $derived(getThemePreset(this.appearance.themeId).kind === 'dark');

  statusMessage = $state('');
  startupWarnings = $state<string[]>([]);
  cursor = $state<CursorMetrics>({
    line: 1,
    col: 1,
    lineCount: 1,
    wordCount: 0,
    charCount: 0,
  });

  private recentlySaved = new Map<string, number>();
  private statusTimer: ReturnType<typeof setTimeout> | null = null;
  private unsubs: Array<() => void> = [];
  private gitSummaryInFlight: Promise<void> | null = null;
  private gitSummaryQueued = false;
  private gitFullInFlight: Promise<void> | null = null;
  private gitFullQueued = false;
  private lastSyncedDirty = false;

  activeTab = $derived.by(() => {
    if (!this.activeTabPath) return null;
    return this.tabs.find((t) => t.path === this.activeTabPath) ?? null;
  });

  dirtyPaths = $derived.by(() => {
    const set = new Set<string>();
    for (const tab of this.tabs) {
      if (tab.dirty) set.add(tab.path);
    }
    return set;
  });

  activeTabRevision = $derived.by(() => {
    if (!this.activeTabPath) return 0;
    return this.tabRevisions[this.activeTabPath] ?? 0;
  });

  gitChangeCount = $derived(this.gitSummary.isRepo ? this.gitSummary.files.length : 0);

  activeFileReviewComments = $derived.by(() => {
    const path = this.activeTabPath;
    if (!path || this.reviewComments.length === 0) return [];
    return this.reviewComments.filter((c) => c.path === path);
  });

  async init(): Promise<void> {
    try {
      const ws = await api.getWorkspace();
      this.applyWorkspace(ws.root, ws.name, ws.files);
    } catch (err) {
      this.notify(`Failed to load workspace: ${err instanceof Error ? err.message : String(err)}`);
    }

    await Promise.all([
      this.refreshSnippets(),
      this.searchCodeNotes('', '', 'all'),
      this.refreshCodeNoteTags(),
      this.detectPDFBrowser(),
      this.refreshTeamConfig(),
      this.refreshGit(),
      this.refreshLicenseAndVersion(),
      this.refreshAppearance(),
      api
        .getStartupWarnings()
        .then((warnings) => {
          this.startupWarnings = warnings;
          if (warnings.length > 0) {
            this.notify(`Startup warning: ${warnings[0]}`, 6000);
          }
        })
        .catch(() => {}),
    ]);

    this.unsubs.push(
      api.onWorkspaceTreeChanged(() => {
        void this.refreshTree();
        void this.refreshGitSummaryOnly();
      }),
      api.onWorkspaceFileChanged((evt) => {
        void this.handleExternalFileEvent(evt);
        if (evt.path === '.doceditor/snippets' || evt.path.startsWith('.doceditor/snippets/')) {
          void this.refreshSnippets();
        }
        if (evt.path === '.doceditor' || evt.path.startsWith('.doceditor/')) {
          void this.refreshTeamConfig();
        }
        void this.refreshGitSummaryOnly();
      })
    );
  }

  private syncDirtyFlag(): void {
    const hasDirty = this.tabs.some((t) => t.dirty);
    if (hasDirty !== this.lastSyncedDirty) {
      this.lastSyncedDirty = hasDirty;
      void api.setHasDirtyTabs(hasDirty).catch(() => {});
    }
  }

  destroy(): void {
    for (const unsub of this.unsubs) unsub();
    this.unsubs = [];
    if (this.statusTimer) clearTimeout(this.statusTimer);
  }

  private applyWorkspace(root: string, name: string, files: FileNode[]): void {
    this.workspaceRoot = root;
    this.workspaceName = name;
    this.files = files;
  }

  notify(msg: string, durationMs = 2800): void {
    this.statusMessage = msg;
    if (this.statusTimer) clearTimeout(this.statusTimer);
    this.statusTimer = setTimeout(() => {
      this.statusMessage = '';
    }, durationMs);
  }

  selectSidebarView(view: SidebarView): void {
    if (this.showSidebar && this.sidebarView === view) {
      this.showSidebar = false;
    } else {
      this.sidebarView = view;
      this.showSidebar = true;
      if (view === 'git') {
        void this.refreshGit();
        void this.refreshTeamConfig();
      }
    }
  }

  async openWorkspaceDialog(): Promise<boolean> {
    if (this.dirtyPaths.size > 0) {
      const proceed = window.confirm(
        `You have ${this.dirtyPaths.size} unsaved file(s). Switch workspace and discard unsaved changes?`
      );
      if (!proceed) return false;
    }
    try {
      const ws = await api.openWorkspaceDialog();
      if (ws.root && ws.root !== this.workspaceRoot) {
        this.tabs = [];
        this.activeTabPath = null;
        this.activeDiff = null;
        this.activePR = null;
        this.pullRequests = [];
        this.reviewComments = [];
        this.expandedDirs = new Set();
        this.syncDirtyFlag();
        this.applyWorkspace(ws.root, ws.name, ws.files);
        await Promise.all([
          this.refreshSnippets(),
          this.refreshTeamConfig(),
          this.refreshGit(),
        ]);
        this.notify(`Opened workspace: ${ws.name}`);
        return true;
      }
      return false;
    } catch (err) {
      this.notify(`Open workspace failed: ${err instanceof Error ? err.message : String(err)}`);
      return false;
    }
  }

  async refreshTree(): Promise<void> {
    try {
      this.files = await api.getFileTree();
    } catch {
      // Ignore transient refresh errors during rapid filesystem changes.
    }
  }

  toggleDir(path: string): void {
    const next = new Set(this.expandedDirs);
    if (next.has(path)) {
      next.delete(path);
    } else {
      next.add(path);
    }
    this.expandedDirs = next;
  }

  async openFile(path: string): Promise<void> {
    this.activeDiff = null;
    const existing = this.tabs.find((t) => t.path === path);
    if (existing) {
      this.activeTabPath = path;
      return;
    }

    try {
      const file = await api.readFile(path);
      const ext = file.name.includes('.') ? file.name.slice(file.name.lastIndexOf('.')).toLowerCase() : '';
      const tab: OpenTab = {
        path: file.path,
        name: file.name,
        extension: ext,
        content: file.content,
        savedContent: file.content,
        dirty: false,
        modifiedAt: file.modifiedAt,
        externallyModified: false,
      };
      this.tabs = [...this.tabs, tab];
      this.tabRevisions = { ...this.tabRevisions, [file.path]: (this.tabRevisions[file.path] ?? 0) + 1 };
      this.activeTabPath = file.path;
    } catch (err) {
      this.notify(`Cannot open ${path}: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  updateActiveContent(newContent: string): void {
    const path = this.activeTabPath;
    if (!path) return;
    const idx = this.tabs.findIndex((t) => t.path === path);
    if (idx === -1) return;
    const tab = this.tabs[idx];
    if (tab.content === newContent) return;
    tab.content = newContent;
    tab.dirty = tab.content !== tab.savedContent;
    this.syncDirtyFlag();
  }

  async saveTab(path?: string): Promise<void> {
    const targetPath = path ?? this.activeTabPath;
    if (!targetPath) return;
    const tab = this.tabs.find((t) => t.path === targetPath);
    if (!tab) return;

    try {
      this.recentlySaved.set(tab.path, Date.now());
      // SaveFile returns formatted content in a single IPC round-trip (OPT-04.2).
      const saved = await api.saveFile(tab.path, tab.content);
      if (saved.content !== tab.content) {
        tab.content = saved.content;
        this.tabRevisions = { ...this.tabRevisions, [tab.path]: (this.tabRevisions[tab.path] ?? 0) + 1 };
      }
      tab.savedContent = tab.content;
      tab.dirty = false;
      tab.externallyModified = false;
      tab.modifiedAt = saved.modifiedAt || Date.now();
      this.syncDirtyFlag();
      this.notify(`Saved ${tab.name}`, 1800);
      void this.refreshGitSummaryOnly();
    } catch (err) {
      this.notify(`Save failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async saveAll(): Promise<void> {
    for (const tab of this.tabs) {
      if (tab.dirty) {
        await this.saveTab(tab.path);
      }
    }
  }

  closeTab(path: string): void {
    const idx = this.tabs.findIndex((t) => t.path === path);
    if (idx === -1) return;

    const nextTabs = this.tabs.filter((t) => t.path !== path);
    this.tabs = nextTabs;

    if (this.activeTabPath === path) {
      if (nextTabs.length === 0) {
        this.activeTabPath = null;
      } else {
        const nextIndex = Math.min(idx, nextTabs.length - 1);
        this.activeTabPath = nextTabs[nextIndex].path;
      }
    }
    this.syncDirtyFlag();
  }

  async reloadTabFromDisk(path: string): Promise<void> {
    const tab = this.tabs.find((t) => t.path === path);
    if (!tab) return;
    try {
      const file = await api.readFile(path);
      tab.content = file.content;
      tab.savedContent = file.content;
      tab.dirty = false;
      tab.modifiedAt = file.modifiedAt;
      tab.externallyModified = false;
      this.tabRevisions = { ...this.tabRevisions, [path]: (this.tabRevisions[path] ?? 0) + 1 };
      this.syncDirtyFlag();
      this.notify(`Reloaded ${tab.name}`, 1800);
    } catch (err) {
      this.notify(`Reload failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  dismissExternalChange(path: string): void {
    const tab = this.tabs.find((t) => t.path === path);
    if (tab) tab.externallyModified = false;
  }

  async createFile(relPath: string): Promise<void> {
    try {
      const created = await api.createFile(relPath);
      await this.refreshTree();
      const parts = created.path.split('/');
      if (parts.length > 1) {
        const nextExpanded = new Set(this.expandedDirs);
        let acc = '';
        for (let i = 0; i < parts.length - 1; i++) {
          acc = acc ? `${acc}/${parts[i]}` : parts[i];
          nextExpanded.add(acc);
        }
        this.expandedDirs = nextExpanded;
      }
      await this.openFile(created.path);
      void this.refreshGitSummaryOnly();
      this.notify(`Created ${created.path}`, 2000);
    } catch (err) {
      this.notify(`Create file failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async createFolder(relPath: string): Promise<void> {
    try {
      const created = await api.createDirectory(relPath);
      await this.refreshTree();
      const nextExpanded = new Set(this.expandedDirs);
      nextExpanded.add(created.path);
      this.expandedDirs = nextExpanded;
      this.notify(`Created folder ${created.path}`, 2000);
    } catch (err) {
      this.notify(`Create folder failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async renamePath(oldPath: string, newPath: string): Promise<boolean> {
    const trimmedOld = oldPath.trim();
    const trimmedNew = newPath.trim().replace(/^\/+/, '');
    if (!trimmedOld || !trimmedNew || trimmedOld === trimmedNew) return false;

    try {
      await api.renamePath(trimmedOld, trimmedNew);
      const oldPrefix = `${trimmedOld}/`;
      const nextRevs = { ...this.tabRevisions };
      for (const tab of this.tabs) {
        if (tab.path === trimmedOld || tab.path.startsWith(oldPrefix)) {
          const prevPath = tab.path;
          const mappedPath =
            tab.path === trimmedOld ? trimmedNew : `${trimmedNew}/${tab.path.slice(oldPrefix.length)}`;
          const newName = mappedPath.includes('/') ? mappedPath.slice(mappedPath.lastIndexOf('/') + 1) : mappedPath;
          const newExt = newName.includes('.') ? newName.slice(newName.lastIndexOf('.')).toLowerCase() : '';
          tab.path = mappedPath;
          tab.name = newName;
          tab.extension = newExt;
          if (this.activeTabPath === prevPath) {
            this.activeTabPath = mappedPath;
          }
          nextRevs[mappedPath] = (nextRevs[prevPath] ?? 0) + 1;
          delete nextRevs[prevPath];
        }
      }
      this.tabRevisions = nextRevs;

      const nextExpanded = new Set<string>();
      for (const dir of this.expandedDirs) {
        if (dir === trimmedOld) {
          nextExpanded.add(trimmedNew);
        } else if (dir.startsWith(oldPrefix)) {
          nextExpanded.add(`${trimmedNew}/${dir.slice(oldPrefix.length)}`);
        } else {
          nextExpanded.add(dir);
        }
      }
      this.expandedDirs = nextExpanded;

      await this.refreshTree();
      void this.refreshGitSummaryOnly();
      this.notify(`Renamed ${trimmedOld} → ${trimmedNew}`, 2200);
      return true;
    } catch (err) {
      this.notify(`Rename failed: ${err instanceof Error ? err.message : String(err)}`, 4000);
      return false;
    }
  }

  async deletePath(path: string, isDir: boolean): Promise<boolean> {
    try {
      await api.deletePath(path);
      if (isDir) {
        const prefix = `${path}/`;
        for (const tab of [...this.tabs]) {
          if (tab.path === path || tab.path.startsWith(prefix)) {
            this.closeTab(tab.path);
          }
        }
      } else {
        this.closeTab(path);
      }
      await this.refreshTree();
      void this.refreshGitSummaryOnly();
      this.notify(`Deleted ${path}`, 2000);
      return true;
    } catch (err) {
      this.notify(`Delete failed: ${err instanceof Error ? err.message : String(err)}`);
      return false;
    }
  }

  // --- Snippets (YAML / MD) ---

  async refreshSnippets(): Promise<void> {
    try {
      this.snippets = await api.listSnippets();
    } catch {
      // Non-fatal
    }
  }

  async saveSnippet(snippet: Snippet): Promise<void> {
    const saved = await api.saveSnippet(snippet);
    await this.refreshSnippets();
    await this.refreshTree();
    await this.refreshTeamConfig();
    this.notify(`Saved snippet ${saved.trigger} (${saved.format?.toUpperCase() || 'YAML'})`);
  }

  async deleteSnippet(id: string): Promise<void> {
    try {
      await api.deleteSnippet(id);
      await this.refreshSnippets();
      await this.refreshTree();
      await this.refreshTeamConfig();
      this.notify('Deleted snippet');
    } catch (err) {
      this.notify(`Delete snippet failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  // --- Code Notes (SQLite FTS5) ---

  async searchCodeNotes(query: string, tag: string, language: string): Promise<void> {
    try {
      this.codeNotes = await api.searchCodeNotes(query, tag, language);
    } catch (err) {
      this.notify(`Search notes failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async refreshCodeNoteTags(): Promise<void> {
    try {
      this.codeNoteTags = await api.listCodeNoteTags();
    } catch {
      // Non-fatal
    }
  }

  async saveCodeNote(note: CodeNote): Promise<void> {
    const saved = await api.saveCodeNote(note);
    await this.refreshCodeNoteTags();
    this.notify(`Saved note: ${saved.title}`);
  }

  async deleteCodeNote(id: string): Promise<void> {
    try {
      await api.deleteCodeNote(id);
      await this.refreshCodeNoteTags();
      this.notify('Deleted code note');
    } catch (err) {
      this.notify(`Delete note failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async togglePinCodeNote(id: string): Promise<void> {
    try {
      const updated = await api.togglePinCodeNote(id);
      this.codeNotes = this.codeNotes
        .map((n) => (n.id === updated.id ? updated : n))
        .sort((a, b) => Number(b.pinned) - Number(a.pinned) || b.updatedAt - a.updatedAt);
    } catch (err) {
      this.notify(`Pin toggle failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  // --- Export (HTML / PDF) ---

  async detectPDFBrowser(override = ''): Promise<BrowserStatus> {
    const status = await api.detectPDFBrowser(override);
    if (!override) {
      this.pdfBrowser = status;
    }
    return status;
  }

  openExportModal(format: 'html' | 'pdf'): void {
    if (!this.activeTab) {
      this.notify('Open a document before exporting.');
      return;
    }
    this.exportInitialFormat = format;
    this.exportModalOpen = true;
  }

  async exportActiveToHTML(opts: HTMLOptions): Promise<void> {
    const tab = this.activeTab;
    if (!tab) return;
    const savedPath = await api.exportHTMLDialog(tab.name, tab.content, { ...opts, sourcePath: tab.path });
    if (savedPath) {
      this.notify(`Exported HTML → ${savedPath}`, 4000);
    }
  }

  async exportActiveToPDF(opts: PDFOptions): Promise<void> {
    const tab = this.activeTab;
    if (!tab) return;
    const savedPath = await api.exportPDFDialog(tab.name, tab.content, { ...opts, sourcePath: tab.path });
    if (savedPath) {
      this.notify(`Exported PDF → ${savedPath}`, 4000);
    }
  }

  // --- Milestone 3: Git Core, Diff, Team Workspaces & PR/MR Reviews ---

  async refreshGitSummaryOnly(): Promise<void> {
    // Coalesce overlapping watcher-triggered Git status refreshes (OPT-04.3).
    if (this.gitSummaryInFlight) {
      this.gitSummaryQueued = true;
      return this.gitSummaryInFlight;
    }
    const run = (async () => {
      try {
        do {
          this.gitSummaryQueued = false;
          this.gitSummary = await api.gitSummary();
        } while (this.gitSummaryQueued);
      } catch {
        // Non-fatal
      } finally {
        this.gitSummaryInFlight = null;
      }
    })();
    this.gitSummaryInFlight = run;
    return run;
  }

  async refreshGit(): Promise<void> {
    if (this.gitFullInFlight) {
      this.gitFullQueued = true;
      return this.gitFullInFlight;
    }
    const run = (async () => {
      try {
        do {
          this.gitFullQueued = false;
          const sum = await api.gitSummary();
          this.gitSummary = sum;
          if (sum.isRepo) {
            const [branches, commits, remote] = await Promise.all([
              api.gitBranches().catch(() => []),
              api.gitRecentCommits(12).catch(() => []),
              api.getReviewRemote(),
            ]);
            this.gitBranches = branches;
            this.gitCommits = commits;
            this.reviewRemote = remote;
          } else {
            this.gitBranches = [];
            this.gitCommits = [];
            this.reviewRemote = null;
          }
        } while (this.gitFullQueued);
      } catch {
        // Non-fatal
      } finally {
        this.gitFullInFlight = null;
      }
    })();
    this.gitFullInFlight = run;
    return run;
  }

  async openDiff(path: string, staged: boolean): Promise<void> {
    try {
      this.activeDiff = await api.gitFileDiff(path, staged);
    } catch (err) {
      this.notify(`Diff failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  closeDiff(): void {
    this.activeDiff = null;
  }

  async stageFile(path: string): Promise<void> {
    try {
      await api.gitStageFile(path);
      await this.refreshGitSummaryOnly();
      if (this.activeDiff && this.activeDiff.path === path) {
        await this.openDiff(path, true);
      }
    } catch (err) {
      this.notify(`Stage failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async stageAll(): Promise<void> {
    try {
      await api.gitStageAll();
      await this.refreshGitSummaryOnly();
      this.notify('Staged all changes', 1800);
    } catch (err) {
      this.notify(`Stage all failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async unstageFile(path: string): Promise<void> {
    try {
      await api.gitUnstageFile(path);
      await this.refreshGitSummaryOnly();
      if (this.activeDiff && this.activeDiff.path === path) {
        await this.openDiff(path, false);
      }
    } catch (err) {
      this.notify(`Unstage failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async unstageAll(): Promise<void> {
    try {
      await api.gitUnstageAll();
      await this.refreshGitSummaryOnly();
      this.notify('Unstaged all changes', 1800);
    } catch (err) {
      this.notify(`Unstage all failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async discardFile(path: string): Promise<void> {
    try {
      const entry = this.gitSummary.files.find((f) => f.path === path);
      await api.gitDiscardFile(path);
      await this.refreshGitSummaryOnly();
      const wsPath = entry?.workspacePath || path;
      if (this.tabs.some((t) => t.path === wsPath)) {
        await this.reloadTabFromDisk(wsPath);
      }
      if (this.activeDiff && this.activeDiff.path === path) {
        this.activeDiff = null;
      }
      this.notify(`Reverted ${path}`, 2000);
    } catch (err) {
      this.notify(`Discard failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async commitStaged(message: string): Promise<boolean> {
    this.gitBusy = true;
    try {
      const c = await api.gitCommit(message);
      await this.refreshGit();
      this.notify(`Committed ${c.shortHash}: ${c.subject}`, 3000);
      return true;
    } catch (err) {
      this.notify(`Commit failed: ${err instanceof Error ? err.message : String(err)}`, 4000);
      return false;
    } finally {
      this.gitBusy = false;
    }
  }

  async createBranch(name: string, checkout = true): Promise<boolean> {
    this.gitBusy = true;
    try {
      await api.gitCreateBranch(name, checkout);
      await this.refreshGit();
      this.notify(`Created branch ${name}`, 2400);
      return true;
    } catch (err) {
      this.notify(`Branch create failed: ${err instanceof Error ? err.message : String(err)}`, 4000);
      return false;
    } finally {
      this.gitBusy = false;
    }
  }

  async checkoutBranch(name: string): Promise<void> {
    this.gitBusy = true;
    try {
      await api.gitCheckoutBranch(name);
      await Promise.all([this.refreshGit(), this.refreshTree(), this.refreshTeamConfig(), this.refreshSnippets()]);
      for (const tab of this.tabs) {
        if (!tab.dirty) {
          await this.reloadTabFromDisk(tab.path);
        }
      }
      this.notify(`Switched to branch ${name}`, 2400);
    } catch (err) {
      this.notify(`Checkout failed: ${err instanceof Error ? err.message : String(err)}`, 4000);
    } finally {
      this.gitBusy = false;
    }
  }

  async gitPull(): Promise<void> {
    this.gitBusy = true;
    try {
      const out = await api.gitPull();
      await Promise.all([this.refreshGit(), this.refreshTree(), this.refreshTeamConfig(), this.refreshSnippets()]);
      this.notify(out.split('\n')[0] || 'Pull completed', 3200);
    } catch (err) {
      this.notify(`Pull failed: ${err instanceof Error ? err.message : String(err)}`, 4500);
    } finally {
      this.gitBusy = false;
    }
  }

  async gitPush(): Promise<void> {
    this.gitBusy = true;
    try {
      const needsUpstream = !this.gitSummary.upstream;
      const out = await api.gitPush(needsUpstream);
      await this.refreshGit();
      this.notify(out.split('\n')[0] || 'Push completed', 3200);
    } catch (err) {
      this.notify(`Push failed: ${err instanceof Error ? err.message : String(err)}`, 4500);
    } finally {
      this.gitBusy = false;
    }
  }

  // --- Team Workspace (.doceditor/) ---

  async refreshTeamConfig(): Promise<void> {
    try {
      this.teamConfig = await api.getTeamConfig();
    } catch {
      // Non-fatal
    }
  }

  async initTeamWorkspace(teamName: string): Promise<void> {
    try {
      this.teamConfig = await api.initTeamWorkspace(teamName);
      await Promise.all([this.refreshTree(), this.refreshSnippets(), this.refreshGitSummaryOnly()]);
      this.notify('Initialized .doceditor/ team workspace', 2600);
    } catch (err) {
      this.notify(`Init team workspace failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  async saveTeamConfig(cfg: TeamConfig): Promise<void> {
    try {
      this.teamConfig = await api.saveTeamConfig(cfg);
      await this.refreshGit();
      this.notify('Saved .doceditor/config.yaml', 2200);
    } catch (err) {
      this.notify(`Save team config failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  // --- GitHub & GitLab PR/MR Reviews ---

  async saveReviewToken(host: string, token: string): Promise<void> {
    await api.saveReviewToken(host, token);
    this.reviewRemote = await api.getReviewRemote();
    this.notify(token.trim() ? `Saved API token for ${host}` : `Cleared API token for ${host}`);
  }

  async loadPullRequests(state = 'open'): Promise<void> {
    this.reviewsLoading = true;
    try {
      this.reviewRemote = await api.getReviewRemote();
      if (!this.reviewRemote) {
        this.pullRequests = [];
        return;
      }
      this.pullRequests = await api.listPullRequests(state);
    } catch (err) {
      this.notify(`Load PR/MR failed: ${err instanceof Error ? err.message : String(err)}`, 4500);
    } finally {
      this.reviewsLoading = false;
    }
  }

  async createPullRequest(req: CreatePRRequest): Promise<PullRequest | null> {
    this.reviewsLoading = true;
    try {
      const created = await api.createPullRequest(req);
      this.pullRequests = [created, ...this.pullRequests];
      this.activePR = created;
      this.reviewComments = [];
      this.notify(`Opened #${created.number}: ${created.title}`, 3500);
      return created;
    } catch (err) {
      this.notify(`Create PR/MR failed: ${err instanceof Error ? err.message : String(err)}`, 4500);
      return null;
    } finally {
      this.reviewsLoading = false;
    }
  }

  async selectPullRequest(pr: PullRequest | null): Promise<void> {
    this.activePR = pr;
    if (!pr) {
      this.reviewComments = [];
      return;
    }
    this.reviewsLoading = true;
    try {
      this.reviewComments = await api.listReviewComments(pr.number);
      this.notify(`Loaded ${this.reviewComments.length} inline review comment(s) for #${pr.number}`, 2400);
    } catch (err) {
      this.notify(`Load comments failed: ${err instanceof Error ? err.message : String(err)}`, 4000);
    } finally {
      this.reviewsLoading = false;
    }
  }

  async addReviewComment(prNumber: number, filePath: string, line: number, body: string): Promise<boolean> {
    try {
      const created = await api.addReviewComment(prNumber, filePath, line, body);
      this.reviewComments = [...this.reviewComments, created];
      this.notify(`Posted review comment on ${filePath}:${line}`, 2400);
      return true;
    } catch (err) {
      this.notify(`Post comment failed: ${err instanceof Error ? err.message : String(err)}`, 4500);
      return false;
    }
  }

  openPalette(mode: PaletteMode): void {
    this.paletteMode = mode;
    this.paletteOpen = true;
  }

  // --- Milestone 4: Offline License & Auto-Updater ---

  async refreshLicenseAndVersion(): Promise<void> {
    try {
      const [st, ver] = await Promise.all([api.getLicenseStatus(), api.getAppVersion()]);
      this.licenseStatus = st;
      this.appVersion = ver;
    } catch {
      // Non-fatal
    }
  }

  async refreshAppearance(): Promise<void> {
    try {
      const loaded = await api.getAppearanceSettings();
      this.appearance = loaded;
      applyAppearanceToDocument(loaded);
      saveCachedAppearance(loaded);
    } catch {
      applyAppearanceToDocument(this.appearance);
    }
  }

  async updateAppearance(patch: Partial<AppearanceSettings>): Promise<void> {
    const next = normalizeAppearance({ ...this.appearance, ...patch });
    this.appearance = next;
    applyAppearanceToDocument(next);
    saveCachedAppearance(next);
    try {
      await api.saveAppearanceSettings(next);
    } catch {
      // Cached in localStorage even if backend save is unavailable
    }
  }

  async resetAppearance(): Promise<void> {
    await this.updateAppearance(DEFAULT_APPEARANCE);
    this.notify('Reset appearance to defaults', 2000);
  }

  adjustEditorFontSize(delta: number): void {
    const nextSize = Math.max(12, Math.min(22, this.appearance.editorFontSize + delta));
    if (nextSize === this.appearance.editorFontSize) return;
    void this.updateAppearance({ editorFontSize: nextSize });
    this.notify(`Editor font size: ${nextSize}px`, 1400);
  }

  openSettingsModal(tab: 'appearance' | 'license' | 'updates' = 'appearance'): void {
    this.settingsInitialTab = tab;
    this.settingsModalOpen = true;
  }

  async importLicenseFile(): Promise<void> {
    const st = await api.importLicenseDialog();
    this.licenseStatus = st;
    if (st.valid && st.license) {
      this.notify(`Activated Enterprise license for ${st.license.organization}`, 3500);
    }
  }

  async installLicenseText(raw: string): Promise<void> {
    const st = await api.installLicenseText(raw);
    this.licenseStatus = st;
    if (st.valid && st.license) {
      this.notify(`Activated Enterprise license for ${st.license.organization}`, 3500);
    }
  }

  async removeLicense(): Promise<void> {
    this.licenseStatus = await api.removeLicense();
    this.notify('Removed enterprise license (Community mode)', 2400);
  }

  async checkForUpdates(manifestUrl: string): Promise<UpdateCheckResult> {
    return api.checkForUpdates(manifestUrl);
  }

  async downloadVerifiedUpdate(manifestUrl: string): Promise<UpdateDownloadResult> {
    const res = await api.downloadVerifiedUpdate(manifestUrl);
    this.notify(`Verified update v${res.version} saved to ${res.filePath}`, 4500);
    return res;
  }

  async launchVerifiedUpdate(filePath: string): Promise<void> {
    await api.launchVerifiedUpdate(filePath);
    this.notify('Opened verified update package', 2800);
  }

  async openExternalURL(url: string): Promise<void> {
    try {
      await api.openExternalURL(url);
    } catch (err) {
      this.notify(`Cannot open link: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  resolveWorkspacePathForGitFile(repoPath: string): string {
    const entry = this.gitSummary.files.find((f) => f.path === repoPath);
    return entry?.workspacePath || repoPath;
  }

  closePalette(): void {
    this.paletteOpen = false;
  }

  private async handleExternalFileEvent(evt: FileChangeEvent): Promise<void> {
    const tab = this.tabs.find((t) => t.path === evt.path);
    if (!tab) return;

    const savedAt = this.recentlySaved.get(evt.path) ?? 0;
    if (Date.now() - savedAt < 650) {
      return;
    }

    if (evt.op === 'remove' || evt.op === 'rename') {
      tab.externallyModified = true;
      tab.dirty = true;
      return;
    }

    if (evt.op === 'write' || evt.op === 'create') {
      if (!tab.dirty) {
        await this.reloadTabFromDisk(evt.path);
      } else {
        tab.externallyModified = true;
      }
    }
  }
}
