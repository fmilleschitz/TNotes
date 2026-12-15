import * as WailsApp from '../../wailsjs/go/app/App';
import {
  app as appModels,
  git as gitModels,
  snippets as snippetModels,
  workspace as workspaceModels,
} from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import {
  loadCachedAppearance,
  normalizeAppearance,
  saveCachedAppearance,
  type AppearanceSettings,
} from './appearance';
import type {
  AppVersionInfo,
  BrowserStatus,
  CodeNote,
  CreatePRRequest,
  FileChangeEvent,
  FileContent,
  FileNode,
  GitBranchInfo,
  GitCommitInfo,
  GitFileDiff,
  GitRepoSummary,
  HTMLOptions,
  LicenseStatus,
  PDFOptions,
  PullRequest,
  ReviewComment,
  ReviewRemoteInfo,
  Snippet,
  TagCount,
  TeamConfig,
  UpdateCheckResult,
  UpdateDownloadResult,
  WorkspaceInfo,
} from './types';

function isWailsRuntime(): boolean {
  return typeof window !== 'undefined' && typeof (window as unknown as Record<string, unknown>).go === 'object';
}

async function wailsOr<T>(fallback: T, fn: () => Promise<unknown>): Promise<T> {
  if (!isWailsRuntime()) return fallback;
  const res = await fn();
  return (res ?? fallback) as T;
}

const EMPTY_GIT_SUMMARY: GitRepoSummary = {
  gitAvailable: false,
  isRepo: false,
  root: '',
  branch: '',
  ahead: 0,
  behind: 0,
  detached: false,
  files: [],
  clean: true,
};

function toWorkspaceInfo(info: { root?: string; name?: string; files?: unknown[] }): WorkspaceInfo {
  return { root: info.root ?? '', name: info.name ?? '', files: (info.files ?? []) as FileNode[] };
}

// --- Workspace & Files ---

export async function getWorkspace(): Promise<WorkspaceInfo> {
  if (!isWailsRuntime()) return { root: '', name: 'Browser Preview', files: [] };
  return toWorkspaceInfo(await WailsApp.GetWorkspace());
}

export async function openWorkspaceDialog(): Promise<WorkspaceInfo> {
  if (!isWailsRuntime()) return getWorkspace();
  return toWorkspaceInfo(await WailsApp.OpenWorkspaceDialog());
}

export const getFileTree = (): Promise<FileNode[]> => wailsOr([], () => WailsApp.GetFileTree());
export const readFile = (relPath: string): Promise<FileContent> => WailsApp.ReadFile(relPath);
export const saveFile = (relPath: string, content: string): Promise<FileContent> => WailsApp.SaveFile(relPath, content);
export const getStartupWarnings = (): Promise<string[]> => wailsOr([], () => WailsApp.GetStartupWarnings());
export const setHasDirtyTabs = (dirty: boolean): Promise<void> => wailsOr(undefined, () => WailsApp.SetHasDirtyTabs(dirty));

export async function openExternalURL(url: string): Promise<void> {
  if (!isWailsRuntime()) {
    window.open(url, '_blank', 'noopener,noreferrer');
    return;
  }
  await WailsApp.OpenExternalURL(url);
}

export const createFile = (relPath: string): Promise<FileNode> => WailsApp.CreateFile(relPath) as Promise<FileNode>;
export const createDirectory = (relPath: string): Promise<FileNode> => WailsApp.CreateDirectory(relPath) as Promise<FileNode>;
export const renamePath = (oldRelPath: string, newRelPath: string): Promise<void> => WailsApp.RenamePath(oldRelPath, newRelPath);
export const deletePath = (relPath: string): Promise<void> => WailsApp.DeletePath(relPath);

export async function renderMarkdown(text: string): Promise<string> {
  if (!isWailsRuntime()) return `<pre>${text.replace(/</g, '&lt;')}</pre>`;
  return WailsApp.RenderMarkdown(text);
}

export async function renderDocument(filePath: string, text: string): Promise<string> {
  if (!isWailsRuntime()) return renderMarkdown(text);
  const lower = filePath.toLowerCase();
  if (lower.endsWith('.md') || lower.endsWith('.markdown') || lower.endsWith('.mdx')) {
    return WailsApp.RenderMarkdown(text);
  }
  return WailsApp.RenderDocument(filePath, text);
}

// --- Snippets (YAML / MD) & Code Notes (SQLite FTS5) ---

export const listSnippets = (): Promise<Snippet[]> => wailsOr([], () => WailsApp.ListSnippets());
export const saveSnippet = (snippet: Snippet): Promise<Snippet> =>
  WailsApp.SaveSnippet(snippetModels.Snippet.createFrom(snippet)) as Promise<Snippet>;
export const deleteSnippet = (id: string): Promise<void> => WailsApp.DeleteSnippet(id);

export const searchCodeNotes = (query: string, tag: string, language: string): Promise<CodeNote[]> =>
  wailsOr([], () => WailsApp.SearchCodeNotes(query, tag, language));
export const listCodeNoteTags = (): Promise<TagCount[]> => wailsOr([], () => WailsApp.ListCodeNoteTags());
export const saveCodeNote = (note: CodeNote): Promise<CodeNote> =>
  WailsApp.SaveCodeNote(snippetModels.CodeNote.createFrom(note)) as Promise<CodeNote>;
export const deleteCodeNote = (id: string): Promise<void> => WailsApp.DeleteCodeNote(id);
export const togglePinCodeNote = (id: string): Promise<CodeNote> => WailsApp.TogglePinCodeNote(id) as Promise<CodeNote>;

// --- HTML & Headless PDF Export ---

export async function detectPDFBrowser(override = ''): Promise<BrowserStatus> {
  const status = await wailsOr<BrowserStatus>({ found: false, path: '', name: '' }, () => WailsApp.DetectPDFBrowser(override));
  return { found: Boolean(status.found), path: status.path ?? '', name: status.name ?? '', isWslWindows: status.isWslWindows };
}

export const exportHTMLDialog = (defaultName: string, markdown: string, opts: HTMLOptions): Promise<string> =>
  WailsApp.ExportHTMLDialog(defaultName, markdown, appModels.HTMLExportOptions.createFrom(opts));
export const exportPDFDialog = (defaultName: string, markdown: string, opts: PDFOptions): Promise<string> =>
  WailsApp.ExportPDFDialog(defaultName, markdown, appModels.PDFExportOptions.createFrom(opts));

// --- Git Core Workflows ---

export async function gitSummary(): Promise<GitRepoSummary> {
  if (!isWailsRuntime()) return { ...EMPTY_GIT_SUMMARY, files: [] };
  const sum = await WailsApp.GitSummary();
  return {
    gitAvailable: Boolean(sum.gitAvailable),
    isRepo: Boolean(sum.isRepo),
    root: sum.root ?? '',
    branch: sum.branch ?? '',
    upstream: sum.upstream,
    ahead: sum.ahead ?? 0,
    behind: sum.behind ?? 0,
    detached: Boolean(sum.detached),
    remoteName: sum.remoteName,
    remoteUrl: sum.remoteUrl,
    files: (sum.files ?? []) as GitRepoSummary['files'],
    clean: Boolean(sum.clean),
  };
}

export const gitBranches = (): Promise<GitBranchInfo[]> => wailsOr([], () => WailsApp.GitBranches());
export const gitCreateBranch = (name: string, checkout = true): Promise<void> => WailsApp.GitCreateBranch(name, checkout);
export const gitCheckoutBranch = (name: string): Promise<void> => WailsApp.GitCheckoutBranch(name);
export const gitStageFile = (relPath: string): Promise<void> => WailsApp.GitStageFile(relPath);
export const gitStageAll = (): Promise<void> => WailsApp.GitStageAll();
export const gitUnstageFile = (relPath: string): Promise<void> => WailsApp.GitUnstageFile(relPath);
export const gitUnstageAll = (): Promise<void> => WailsApp.GitUnstageAll();
export const gitDiscardFile = (relPath: string): Promise<void> => WailsApp.GitDiscardFile(relPath);
export const gitCommit = (message: string): Promise<GitCommitInfo> => WailsApp.GitCommit(message) as Promise<GitCommitInfo>;
export const gitPull = (): Promise<string> => WailsApp.GitPull();
export const gitPush = (setUpstream: boolean): Promise<string> => WailsApp.GitPush(setUpstream);
export const gitRecentCommits = (limit = 12): Promise<GitCommitInfo[]> => wailsOr([], () => WailsApp.GitRecentCommits(limit));
export const gitFileDiff = (relPath: string, staged: boolean): Promise<GitFileDiff> =>
  WailsApp.GitFileDiff(relPath, staged) as Promise<GitFileDiff>;

// --- Team Workspaces & GitHub/GitLab Reviews ---

export const getTeamConfig = (): Promise<TeamConfig | null> => wailsOr(null, () => WailsApp.GetTeamConfig());
export const initTeamWorkspace = (teamName: string): Promise<TeamConfig> => WailsApp.InitTeamWorkspace(teamName) as Promise<TeamConfig>;
export const saveTeamConfig = (cfg: TeamConfig): Promise<TeamConfig> =>
  WailsApp.SaveTeamConfig(workspaceModels.TeamConfig.createFrom(cfg)) as Promise<TeamConfig>;

export async function getReviewRemote(): Promise<ReviewRemoteInfo | null> {
  if (!isWailsRuntime()) return null;
  try {
    return (await WailsApp.GetReviewRemote()) as ReviewRemoteInfo;
  } catch {
    return null;
  }
}

export const saveReviewToken = (host: string, token: string): Promise<void> => WailsApp.SaveReviewToken(host, token);
export const listPullRequests = (state = 'open'): Promise<PullRequest[]> => wailsOr([], () => WailsApp.ListPullRequests(state));
export const createPullRequest = (req: CreatePRRequest): Promise<PullRequest> =>
  WailsApp.CreatePullRequest(gitModels.CreatePRRequest.createFrom(req)) as Promise<PullRequest>;
export const listReviewComments = (prNumber: number): Promise<ReviewComment[]> =>
  wailsOr([], () => WailsApp.ListReviewComments(prNumber));
export const addReviewComment = (prNumber: number, filePath: string, line: number, body: string): Promise<ReviewComment> =>
  WailsApp.AddReviewComment(prNumber, filePath, line, body) as Promise<ReviewComment>;

// --- Offline Ed25519 Licensing, Auto-Updater & Appearance ---

export const getLicenseStatus = (): Promise<LicenseStatus> =>
  wailsOr({ valid: false, mode: 'community', daysRemaining: 0, features: [] }, () => WailsApp.GetLicenseStatus());
export const importLicenseDialog = (): Promise<LicenseStatus> => WailsApp.ImportLicenseDialog() as unknown as Promise<LicenseStatus>;
export const installLicenseText = (raw: string): Promise<LicenseStatus> => WailsApp.InstallLicenseText(raw) as unknown as Promise<LicenseStatus>;
export const removeLicense = (): Promise<LicenseStatus> => WailsApp.RemoveLicense() as unknown as Promise<LicenseStatus>;
export const getAppVersion = (): Promise<AppVersionInfo> =>
  wailsOr({ version: '0.4.0', platform: 'browser', defaultManifestUrl: '' }, () => WailsApp.GetAppVersion());
export const checkForUpdates = (manifestUrl: string): Promise<UpdateCheckResult> =>
  WailsApp.CheckForUpdates(manifestUrl) as unknown as Promise<UpdateCheckResult>;
export const downloadVerifiedUpdate = (manifestUrl: string): Promise<UpdateDownloadResult> =>
  WailsApp.DownloadVerifiedUpdate(manifestUrl) as Promise<UpdateDownloadResult>;
export const launchVerifiedUpdate = (filePath: string): Promise<void> =>
  wailsOr(undefined, () => WailsApp.LaunchVerifiedUpdate(filePath));
export const hasLicenseFeature = (feature: string): Promise<boolean> => wailsOr(false, () => WailsApp.HasLicenseFeature(feature));

export async function getAppearanceSettings(): Promise<AppearanceSettings> {
  if (!isWailsRuntime()) return loadCachedAppearance();
  return normalizeAppearance((await WailsApp.GetAppearanceSettings()) as Partial<AppearanceSettings>);
}

export async function saveAppearanceSettings(cfg: AppearanceSettings): Promise<AppearanceSettings> {
  const normalized = normalizeAppearance(cfg);
  saveCachedAppearance(normalized);
  if (!isWailsRuntime()) return normalized;
  return normalizeAppearance(
    (await WailsApp.SaveAppearanceSettings(appModels.AppearanceSettings.createFrom(normalized))) as Partial<AppearanceSettings>
  );
}

// --- Live File-Watcher Events ---

export function onWorkspaceTreeChanged(handler: () => void): () => void {
  return isWailsRuntime() ? EventsOn('workspace:tree-changed', () => handler()) : () => {};
}

export function onWorkspaceFileChanged(handler: (evt: FileChangeEvent) => void): () => void {
  if (!isWailsRuntime()) return () => {};
  return EventsOn('workspace:file-changed', (evt: FileChangeEvent) => {
    if (evt && typeof evt.path === 'string') handler(evt);
  });
}
