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
export type SidebarView = 'files' | 'notes' | 'snippets';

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
}

export interface BrowserStatus {
  found: boolean;
  path: string;
  name: string;
  isWslWindows?: boolean;
}
