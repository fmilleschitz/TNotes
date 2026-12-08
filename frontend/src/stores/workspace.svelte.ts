import * as api from '../lib/api';
import type { CursorMetrics, FileChangeEvent, FileNode, OpenTab, PaletteMode } from '../lib/types';

export class WorkspaceStore {
  workspaceRoot = $state('');
  workspaceName = $state('');
  files = $state<FileNode[]>([]);
  expandedDirs = $state<Set<string>>(new Set());

  tabs = $state<OpenTab[]>([]);
  activeTabPath = $state<string | null>(null);
  tabRevisions = $state<Record<string, number>>({});

  showSidebar = $state(true);
  showPreview = $state(true);
  scrollSyncEnabled = $state(true);
  sidebarWidth = $state(250);
  editorSplitRatio = $state(0.5);

  paletteOpen = $state(false);
  paletteMode = $state<PaletteMode>('files');

  statusMessage = $state('');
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

  async init(): Promise<void> {
    try {
      const ws = await api.getWorkspace();
      this.applyWorkspace(ws.root, ws.name, ws.files);
    } catch (err) {
      this.notify(`Failed to load workspace: ${err instanceof Error ? err.message : String(err)}`);
    }

    this.unsubs.push(
      api.onWorkspaceTreeChanged(() => {
        void this.refreshTree();
      }),
      api.onWorkspaceFileChanged((evt) => {
        void this.handleExternalFileEvent(evt);
      })
    );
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

  notify(msg: string, durationMs = 2600): void {
    this.statusMessage = msg;
    if (this.statusTimer) clearTimeout(this.statusTimer);
    this.statusTimer = setTimeout(() => {
      this.statusMessage = '';
    }, durationMs);
  }

  async openWorkspaceDialog(): Promise<void> {
    try {
      const ws = await api.openWorkspaceDialog();
      if (ws.root && ws.root !== this.workspaceRoot) {
        this.tabs = [];
        this.activeTabPath = null;
        this.expandedDirs = new Set();
        this.applyWorkspace(ws.root, ws.name, ws.files);
        this.notify(`Opened workspace: ${ws.name}`);
      }
    } catch (err) {
      this.notify(`Open workspace failed: ${err instanceof Error ? err.message : String(err)}`);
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
  }

  async saveTab(path?: string): Promise<void> {
    const targetPath = path ?? this.activeTabPath;
    if (!targetPath) return;
    const tab = this.tabs.find((t) => t.path === targetPath);
    if (!tab) return;

    try {
      this.recentlySaved.set(tab.path, Date.now());
      await api.saveFile(tab.path, tab.content);
      tab.savedContent = tab.content;
      tab.dirty = false;
      tab.externallyModified = false;
      tab.modifiedAt = Date.now();
      this.notify(`Saved ${tab.name}`, 1800);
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
      // Auto-expand parent folders so the new file is visible in the tree.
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

  async deletePath(path: string, isDir: boolean): Promise<void> {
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
      this.notify(`Deleted ${path}`, 2000);
    } catch (err) {
      this.notify(`Delete failed: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  openPalette(mode: PaletteMode): void {
    this.paletteMode = mode;
    this.paletteOpen = true;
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
