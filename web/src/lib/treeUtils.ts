import type { TreeNode } from "../types";

interface MutableFolderNode {
  folders: Map<string, MutableFolderNode>;
  files: Map<string, string>;
}

function createMutableFolderNode(): MutableFolderNode {
  return {
    folders: new Map(),
    files: new Map()
  };
}

function normalizePath(path: string): string {
  return path
    .replace(/\\/g, "/")
    .split("/")
    .filter((segment) => segment.length > 0)
    .join("/");
}

function toTreeNodes(node: MutableFolderNode): TreeNode[] {
  const folders = Array.from(node.folders.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([name, child]): TreeNode => ({
      name,
      children: toTreeNodes(child)
    }));

  const files = Array.from(node.files.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([name, path]): TreeNode => ({
      name,
      path
    }));

  return [...folders, ...files];
}

export function buildPathTree(paths: string[]): TreeNode[] {
  const root = createMutableFolderNode();

  for (const rawPath of paths) {
    const normalizedPath = normalizePath(rawPath);
    if (!normalizedPath) {
      continue;
    }

    const segments = normalizedPath.split("/");
    const fileName = segments[segments.length - 1];
    let current = root;

    for (const folderName of segments.slice(0, -1)) {
      const existing = current.folders.get(folderName);
      if (existing) {
        current = existing;
        continue;
      }

      const next = createMutableFolderNode();
      current.folders.set(folderName, next);
      current = next;
    }

    current.files.set(fileName, normalizedPath);
  }

  return toTreeNodes(root);
}
