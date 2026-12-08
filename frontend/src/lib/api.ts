import * as WailsApp from '../../wailsjs/go/app/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import type { FileChangeEvent, FileContent, FileNode, WorkspaceInfo } from './types';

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
  // Route through RenderMarkdown for Markdown files (Spec.md M1), and RenderDocument for other formats.
  const lower = filePath.toLowerCase();
  if (lower.endsWith('.md') || lower.endsWith('.markdown') || lower.endsWith('.mdx')) {
    return WailsApp.RenderMarkdown(text);
  }
  return WailsApp.RenderDocument(filePath, text);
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
