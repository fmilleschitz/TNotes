export interface FileNode {
  name: string;
  path: string;
  isDir: boolean;
  extension?: string;
  children?: FileNode[];
}

export interface FileContent {
  path: string;
  name: string;
  content: string;
  modifiedAt: number;
}

export interface WorkspaceInfo {
  root: string;
  name: string;
  files: FileNode[];
}

export interface FileChangeEvent {
  path: string;
  op: 'write' | 'create' | 'remove' | 'rename' | string;
}

export interface OpenTab {
  path: string;
  name: string;
  extension: string;
  content: string;
  savedContent: string;
  dirty: boolean;
  modifiedAt: number;
  externallyModified: boolean;
}

export interface CursorMetrics {
  line: number;
  col: number;
  lineCount: number;
  wordCount: number;
  charCount: number;
}

export type PaletteMode = 'files' | 'commands';
export type SidebarView = 'files' | 'notes' | 'snippets' | 'git';

export interface CommandItem {
  id: string;
  label: string;
  category: string;
  shortcut?: string;
  run: () => void | Promise<void>;
}

export interface Snippet {
  id: string;
  title: string;
  trigger: string;
  language: string;
  body: string;
  description?: string;
  tags?: string[];
  scope: 'user' | 'workspace' | string;
  filePath?: string;
  format?: 'yaml' | 'md' | string;
}

export interface CodeNote {
  id: string;
  title: string;
  language: string;
  code: string;
  description: string;
  tags: string[];
  pinned: boolean;
  createdAt: number;
  updatedAt: number;
}

export interface TagCount {
  tag: string;
  count: number;
}

export interface HTMLOptions {
  title: string;
  subtitle?: string;
  author?: string;
  includeMath: boolean;
  includeToc: boolean;
  theme: 'light' | 'dark' | string;
  sourcePath?: string;
}

export interface PDFOptions {
  title: string;
  subtitle?: string;
  author?: string;
  date?: string;
  includeToc: boolean;
  includeCover: boolean;
  includeMath: boolean;
  pageSize?: string;
  browserOverride?: string;
  sourcePath?: string;
}

export interface BrowserStatus {
  found: boolean;
  path: string;
  name: string;
  isWslWindows?: boolean;
}

// --- Milestone 3: Git, Diff, Team Workspaces (.doceditor/) & Review APIs ---

export interface GitFileStatus {
  path: string;
  workspacePath?: string;
  origPath?: string;
  index: string;
  workDir: string;
  staged: boolean;
  unstaged: boolean;
  untracked: boolean;
  conflict: boolean;
}

export interface GitRepoSummary {
  gitAvailable: boolean;
  isRepo: boolean;
  root: string;
  branch: string;
  upstream?: string;
  ahead: number;
  behind: number;
  detached: boolean;
  remoteName?: string;
  remoteUrl?: string;
  files: GitFileStatus[];
  clean: boolean;
}

export interface GitBranchInfo {
  name: string;
  current: boolean;
  upstream?: string;
  lastCommit?: string;
}

export interface GitCommitInfo {
  hash: string;
  shortHash: string;
  subject: string;
  author: string;
  date: string;
}

export interface GitFileDiff {
  path: string;
  original: string;
  modified: string;
  originalLabel: string;
  modifiedLabel: string;
  staged: boolean;
  isBinary: boolean;
  isNew: boolean;
  isDeleted: boolean;
}

export interface FormattingRules {
  tabSize: number;
  insertSpaces: boolean;
  lineWrapping: boolean;
  trimTrailingWhitespace: boolean;
  insertFinalNewline: boolean;
  maxLineLength?: number;
}

export interface ExportDefaults {
  theme: string;
  pageSize: string;
  author?: string;
  includeCover: boolean;
  includeToc: boolean;
  includeMath: boolean;
  customCss?: string;
}

export interface ReviewSettings {
  provider?: string;
  baseUrl?: string;
  defaultTarget?: string;
}

export interface TeamConfig {
  initialized: boolean;
  configPath?: string;
  name?: string;
  formatting: FormattingRules;
  export: ExportDefaults;
  review: ReviewSettings;
  templates: string[];
  teamSnippetCount: number;
}

export interface ReviewRemoteInfo {
  provider: 'github' | 'gitlab' | string;
  host: string;
  apiHost?: string;
  apiBaseUrl: string;
  owner: string;
  repo: string;
  projectPath: string;
  webUrl: string;
  hasToken: boolean;
  crossHostOverride?: boolean;
}

export interface PullRequest {
  number: number;
  title: string;
  description: string;
  state: string;
  author: string;
  sourceBranch: string;
  targetBranch: string;
  url: string;
  draft: boolean;
  updatedAt: string;
  headSha?: string;
}

export interface CreatePRRequest {
  title: string;
  description: string;
  sourceBranch: string;
  targetBranch: string;
  draft: boolean;
}

export interface ReviewComment {
  id: string;
  path: string;
  line: number;
  side: string;
  author: string;
  body: string;
  createdAt: string;
  resolved: boolean;
  discussionId?: string;
  url?: string;
}

// --- Milestone 4: Offline Ed25519 Licensing & SHA-256 Auto-Updater ---

export interface LicensePayload {
  id: string;
  organization: string;
  seatEmail?: string;
  seats: number;
  features: string[];
  issuedAt: string;
  expiresAt: string;
}

export interface LicenseStatus {
  valid: boolean;
  mode: 'community' | 'enterprise' | 'expired' | 'invalid' | string;
  license?: LicensePayload;
  filePath?: string;
  error?: string;
  daysRemaining: number;
  features: string[];
}

export interface AppVersionInfo {
  version: string;
  platform: string;
  defaultManifestUrl: string;
}

export interface UpdateArtifact {
  url: string;
  sha256: string;
  size?: number;
  kind?: string;
}

export interface UpdateCheckResult {
  currentVersion: string;
  latestVersion: string;
  updateAvailable: boolean;
  platform: string;
  publishedAt?: string;
  releaseNotes?: string;
  manifestUrl: string;
  artifact?: UpdateArtifact;
}

export interface UpdateDownloadResult {
  version: string;
  filePath: string;
  sha256: string;
  size: number;
  verified: boolean;
}
