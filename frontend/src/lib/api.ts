import * as WailsApp from '../../wailsjs/go/app/App';
import { app as appModels, snippets as snippetModels } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import type {
  BrowserStatus,
  CodeNote,
  FileChangeEvent,
  FileContent,
  FileNode,
  HTMLOptions,
  PDFOptions,
  Snippet,
  TagCount,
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

export async function saveFile(relPath: string, content: string): Promise<void> {
  await WailsApp.SaveFile(relPath, content);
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
