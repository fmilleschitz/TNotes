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

export async function getWorkspace(): Promise<WorkspaceInfo> {
  if (!isWailsRuntime()) {
    return { root: '', name: 'Browser Preview', files: [] };
  }
  const info = await WailsApp.GetWorkspace();
  return {
    root: info.root ?? '',
    name: info.name ?? '',
    files: (info.files ?? []) as FileNode[],
  };
}

export async function openWorkspaceDialog(): Promise<WorkspaceInfo> {
  if (!isWailsRuntime()) {
    return getWorkspace();
  }
  const info = await WailsApp.OpenWorkspaceDialog();
  return {
    root: info.root ?? '',
    name: info.name ?? '',
    files: (info.files ?? []) as FileNode[],
  };
}

export async function getFileTree(): Promise<FileNode[]> {
  if (!isWailsRuntime()) return [];
  const files = await WailsApp.GetFileTree();
  return (files ?? []) as FileNode[];
}

export async function readFile(relPath: string): Promise<FileContent> {
  const file = await WailsApp.ReadFile(relPath);
  return {
    path: file.path,
    name: file.name,
    content: file.content,
    modifiedAt: file.modifiedAt,
  };
}

export async function saveFile(relPath: string, content: string): Promise<FileContent> {
  const saved = await WailsApp.SaveFile(relPath, content);
  return {
    path: saved.path,
    name: saved.name,
    content: saved.content,
    modifiedAt: saved.modifiedAt,
  };
}

export async function getStartupWarnings(): Promise<string[]> {
  if (!isWailsRuntime()) return [];
  const warnings = await WailsApp.GetStartupWarnings();
  return warnings ?? [];
}

export async function setHasDirtyTabs(dirty: boolean): Promise<void> {
  if (!isWailsRuntime()) return;
  await WailsApp.SetHasDirtyTabs(dirty);
}

export async function openExternalURL(url: string): Promise<void> {
  if (!isWailsRuntime()) {
    window.open(url, '_blank', 'noopener,noreferrer');
    return;
  }
  await WailsApp.OpenExternalURL(url);
}

export async function createFile(relPath: string): Promise<FileNode> {
  const node = await WailsApp.CreateFile(relPath);
  return node as FileNode;
}

export async function createDirectory(relPath: string): Promise<FileNode> {
  const node = await WailsApp.CreateDirectory(relPath);
  return node as FileNode;
}

export async function renamePath(oldRelPath: string, newRelPath: string): Promise<void> {
  await WailsApp.RenamePath(oldRelPath, newRelPath);
}

export async function deletePath(relPath: string): Promise<void> {
  await WailsApp.DeletePath(relPath);
}

export async function renderMarkdown(text: string): Promise<string> {
  if (!isWailsRuntime()) {
    return `<pre>${text.replace(/</g, '&lt;')}</pre>`;
  }
  return WailsApp.RenderMarkdown(text);
}

export async function renderDocument(filePath: string, text: string): Promise<string> {
  if (!isWailsRuntime()) {
    return renderMarkdown(text);
  }
  const lower = filePath.toLowerCase();
  if (lower.endsWith('.md') || lower.endsWith('.markdown') || lower.endsWith('.mdx')) {
    return WailsApp.RenderMarkdown(text);
  }
  return WailsApp.RenderDocument(filePath, text);
}

// --- Milestone 2: Snippets (YAML / MD) ---

export async function listSnippets(): Promise<Snippet[]> {
  if (!isWailsRuntime()) return [];
  const items = await WailsApp.ListSnippets();
  return (items ?? []) as Snippet[];
}

export async function saveSnippet(snippet: Snippet): Promise<Snippet> {
  const saved = await WailsApp.SaveSnippet(snippetModels.Snippet.createFrom(snippet));
  return saved as Snippet;
}

export async function deleteSnippet(id: string): Promise<void> {
  await WailsApp.DeleteSnippet(id);
}

// --- Milestone 2: Code Notes (SQLite FTS5) ---

export async function searchCodeNotes(
  query: string,
  tag: string,
  language: string
): Promise<CodeNote[]> {
  if (!isWailsRuntime()) return [];
  const items = await WailsApp.SearchCodeNotes(query, tag, language);
  return (items ?? []) as CodeNote[];
}

export async function listCodeNoteTags(): Promise<TagCount[]> {
  if (!isWailsRuntime()) return [];
  const items = await WailsApp.ListCodeNoteTags();
  return (items ?? []) as TagCount[];
}

export async function saveCodeNote(note: CodeNote): Promise<CodeNote> {
  const saved = await WailsApp.SaveCodeNote(snippetModels.CodeNote.createFrom(note));
  return saved as CodeNote;
}

export async function deleteCodeNote(id: string): Promise<void> {
  await WailsApp.DeleteCodeNote(id);
}

export async function togglePinCodeNote(id: string): Promise<CodeNote> {
  const updated = await WailsApp.TogglePinCodeNote(id);
  return updated as CodeNote;
}

// --- Milestone 2: HTML & Headless PDF Export ---

export async function detectPDFBrowser(override = ''): Promise<BrowserStatus> {
  if (!isWailsRuntime()) {
    return { found: false, path: '', name: '' };
  }
  const status = await WailsApp.DetectPDFBrowser(override);
  return {
    found: Boolean(status.found),
    path: status.path ?? '',
    name: status.name ?? '',
    isWslWindows: status.isWslWindows,
  };
}

export async function exportHTMLDialog(
  defaultName: string,
  markdown: string,
  opts: HTMLOptions
): Promise<string> {
  return WailsApp.ExportHTMLDialog(defaultName, markdown, appModels.HTMLExportOptions.createFrom(opts));
}

export async function exportPDFDialog(
  defaultName: string,
  markdown: string,
  opts: PDFOptions
): Promise<string> {
  return WailsApp.ExportPDFDialog(defaultName, markdown, appModels.PDFExportOptions.createFrom(opts));
}

// --- Milestone 3: Git Core Workflows ---

export async function gitSummary(): Promise<GitRepoSummary> {
  if (!isWailsRuntime()) {
    return {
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
  }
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

export async function gitBranches(): Promise<GitBranchInfo[]> {
  if (!isWailsRuntime()) return [];
  const items = await WailsApp.GitBranches();
  return (items ?? []) as GitBranchInfo[];
}

export async function gitCreateBranch(name: string, checkout = true): Promise<void> {
  await WailsApp.GitCreateBranch(name, checkout);
}

export async function gitCheckoutBranch(name: string): Promise<void> {
  await WailsApp.GitCheckoutBranch(name);
}

export async function gitStageFile(relPath: string): Promise<void> {
  await WailsApp.GitStageFile(relPath);
}

export async function gitStageAll(): Promise<void> {
  await WailsApp.GitStageAll();
}

export async function gitUnstageFile(relPath: string): Promise<void> {
  await WailsApp.GitUnstageFile(relPath);
}

export async function gitUnstageAll(): Promise<void> {
  await WailsApp.GitUnstageAll();
}

export async function gitDiscardFile(relPath: string): Promise<void> {
  await WailsApp.GitDiscardFile(relPath);
}

export async function gitCommit(message: string): Promise<GitCommitInfo> {
  const c = await WailsApp.GitCommit(message);
  return c as GitCommitInfo;
}

export async function gitPull(): Promise<string> {
  return WailsApp.GitPull();
}

export async function gitPush(setUpstream: boolean): Promise<string> {
  return WailsApp.GitPush(setUpstream);
}

export async function gitRecentCommits(limit = 12): Promise<GitCommitInfo[]> {
  if (!isWailsRuntime()) return [];
  const list = await WailsApp.GitRecentCommits(limit);
  return (list ?? []) as GitCommitInfo[];
}

export async function gitFileDiff(relPath: string, staged: boolean): Promise<GitFileDiff> {
  const diff = await WailsApp.GitFileDiff(relPath, staged);
  return diff as GitFileDiff;
}

// --- Milestone 3: Shared Team Workspaces (.doceditor/) ---

export async function getTeamConfig(): Promise<TeamConfig | null> {
  if (!isWailsRuntime()) return null;
  const cfg = await WailsApp.GetTeamConfig();
  return cfg as TeamConfig;
}

export async function initTeamWorkspace(teamName: string): Promise<TeamConfig> {
  const cfg = await WailsApp.InitTeamWorkspace(teamName);
  return cfg as TeamConfig;
}

export async function saveTeamConfig(cfg: TeamConfig): Promise<TeamConfig> {
  const saved = await WailsApp.SaveTeamConfig(workspaceModels.TeamConfig.createFrom(cfg));
  return saved as TeamConfig;
}

// --- Milestone 3: GitHub & GitLab Review Workflows ---

export async function getReviewRemote(): Promise<ReviewRemoteInfo | null> {
  if (!isWailsRuntime()) return null;
  try {
    const info = await WailsApp.GetReviewRemote();
    return info as ReviewRemoteInfo;
  } catch {
    return null;
  }
}

export async function saveReviewToken(host: string, token: string): Promise<void> {
  await WailsApp.SaveReviewToken(host, token);
}

export async function listPullRequests(state = 'open'): Promise<PullRequest[]> {
  if (!isWailsRuntime()) return [];
  const prs = await WailsApp.ListPullRequests(state);
  return (prs ?? []) as PullRequest[];
}

export async function createPullRequest(req: CreatePRRequest): Promise<PullRequest> {
  const pr = await WailsApp.CreatePullRequest(gitModels.CreatePRRequest.createFrom(req));
  return pr as PullRequest;
}

export async function listReviewComments(prNumber: number): Promise<ReviewComment[]> {
  if (!isWailsRuntime()) return [];
  const comments = await WailsApp.ListReviewComments(prNumber);
  return (comments ?? []) as ReviewComment[];
}

export async function addReviewComment(
  prNumber: number,
  filePath: string,
  line: number,
  body: string
): Promise<ReviewComment> {
  const comment = await WailsApp.AddReviewComment(prNumber, filePath, line, body);
  return comment as ReviewComment;
}

// --- Milestone 4: Offline Ed25519 Licensing & SHA-256 Auto-Updater ---

export async function getLicenseStatus(): Promise<LicenseStatus> {
  if (!isWailsRuntime()) {
    return { valid: false, mode: 'community', daysRemaining: 0, features: [] };
  }
  const st = await WailsApp.GetLicenseStatus();
  return st as unknown as LicenseStatus;
}

export async function importLicenseDialog(): Promise<LicenseStatus> {
  const st = await WailsApp.ImportLicenseDialog();
  return st as unknown as LicenseStatus;
}

export async function installLicenseText(raw: string): Promise<LicenseStatus> {
  const st = await WailsApp.InstallLicenseText(raw);
  return st as unknown as LicenseStatus;
}

export async function removeLicense(): Promise<LicenseStatus> {
  const st = await WailsApp.RemoveLicense();
  return st as unknown as LicenseStatus;
}

export async function getAppVersion(): Promise<AppVersionInfo> {
  if (!isWailsRuntime()) {
    return { version: '0.4.0', platform: 'browser', defaultManifestUrl: '' };
  }
  const info = await WailsApp.GetAppVersion();
  return info as AppVersionInfo;
}

export async function checkForUpdates(manifestUrl: string): Promise<UpdateCheckResult> {
  const res = await WailsApp.CheckForUpdates(manifestUrl);
  return res as unknown as UpdateCheckResult;
}

export async function downloadVerifiedUpdate(manifestUrl: string): Promise<UpdateDownloadResult> {
  const res = await WailsApp.DownloadVerifiedUpdate(manifestUrl);
  return res as UpdateDownloadResult;
}

export async function launchVerifiedUpdate(filePath: string): Promise<void> {
  if (!isWailsRuntime()) return;
  await WailsApp.LaunchVerifiedUpdate(filePath);
}

export async function hasLicenseFeature(feature: string): Promise<boolean> {
  if (!isWailsRuntime()) return false;
  return WailsApp.HasLicenseFeature(feature);
}

export async function getAppearanceSettings(): Promise<AppearanceSettings> {
  if (!isWailsRuntime()) {
    return loadCachedAppearance();
  }
  const res = await WailsApp.GetAppearanceSettings();
  return normalizeAppearance(res as Partial<AppearanceSettings>);
}

export async function saveAppearanceSettings(cfg: AppearanceSettings): Promise<AppearanceSettings> {
  const normalized = normalizeAppearance(cfg);
  saveCachedAppearance(normalized);
  if (!isWailsRuntime()) {
    return normalized;
  }
  const saved = await WailsApp.SaveAppearanceSettings(
    appModels.AppearanceSettings.createFrom(normalized)
  );
  return normalizeAppearance(saved as Partial<AppearanceSettings>);
}

export function onWorkspaceTreeChanged(handler: () => void): () => void {
  if (!isWailsRuntime()) return () => {};
  return EventsOn('workspace:tree-changed', () => handler());
}

export function onWorkspaceFileChanged(handler: (evt: FileChangeEvent) => void): () => void {
  if (!isWailsRuntime()) return () => {};
  return EventsOn('workspace:file-changed', (evt: FileChangeEvent) => {
    if (evt && typeof evt.path === 'string') {
      handler(evt);
    }
  });
}
