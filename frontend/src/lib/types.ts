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

export interface CommandItem {
  id: string;
  label: string;
  category: string;
  shortcut?: string;
  run: () => void | Promise<void>;
}
