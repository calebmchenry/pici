import { useEffect, useMemo, useState } from "preact/hooks";
import { buildPathTree } from "../lib/treeUtils";
import type { FileEntry, TreeNode } from "../types";

interface DirectorySidebarProps {
  files: FileEntry[];
  currentPath: string | null;
  onSelect: (path: string) => void;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

function normalizePath(path: string): string {
  return path
    .replace(/\\/g, "/")
    .split("/")
    .filter((segment) => segment.length > 0)
    .join("/");
}

function ancestorFolders(path: string | null): string[] {
  if (!path) {
    return [];
  }

  const normalized = normalizePath(path);
  if (!normalized) {
    return [];
  }

  const segments = normalized.split("/");
  const folders = [] as string[];
  for (let index = 0; index < segments.length - 1; index += 1) {
    folders.push(segments.slice(0, index + 1).join("/"));
  }
  return folders;
}

export function DirectorySidebar(props: DirectorySidebarProps) {
  const tree = useMemo(() => buildPathTree(props.files.map((file) => file.path)), [props.files]);
  const [expandedFolders, setExpandedFolders] = useState<Set<string>>(
    () => new Set(ancestorFolders(props.currentPath))
  );

  useEffect(() => {
    const nextAncestors = ancestorFolders(props.currentPath);
    if (nextAncestors.length === 0) {
      return;
    }

    setExpandedFolders((current) => {
      let changed = false;
      const next = new Set(current);
      for (const folderPath of nextAncestors) {
        if (!next.has(folderPath)) {
          next.add(folderPath);
          changed = true;
        }
      }

      return changed ? next : current;
    });
  }, [props.currentPath]);

  const toggleFolder = (folderPath: string) => {
    setExpandedFolders((current) => {
      const next = new Set(current);
      if (next.has(folderPath)) {
        next.delete(folderPath);
      } else {
        next.add(folderPath);
      }
      return next;
    });
  };

  const renderNodes = (nodes: TreeNode[], depth: number, parentPath: string) =>
    nodes.map((node) => {
      const rowStyle = { paddingLeft: `${0.5 + depth * 0.85}rem` };

      if (node.children) {
        const folderPath = parentPath ? `${parentPath}/${node.name}` : node.name;
        const expanded = expandedFolders.has(folderPath);
        return (
          <li key={`folder:${folderPath}`} className="sidebar-tree-node">
            <button
              type="button"
              className="sidebar-folder-button"
              style={rowStyle}
              aria-expanded={expanded}
              onClick={() => toggleFolder(folderPath)}
            >
              <span className={classNames("sidebar-chevron", expanded && "sidebar-chevron-expanded")} aria-hidden="true" />
              <span className="sidebar-folder-icon" aria-hidden="true" />
              <span className="sidebar-node-label">{node.name}</span>
            </button>
            {expanded ? <ul className="sidebar-tree sidebar-tree-nested">{renderNodes(node.children, depth + 1, folderPath)}</ul> : null}
          </li>
        );
      }

      const filePath = node.path;
      if (!filePath) {
        return null;
      }

      const isActive = filePath === props.currentPath;
      return (
        <li key={`file:${filePath}`} className="sidebar-tree-node">
          <button
            type="button"
            className={classNames("sidebar-file-button", isActive && "sidebar-file-button-active")}
            style={rowStyle}
            aria-label={node.name}
            aria-pressed={isActive}
            onClick={() => props.onSelect(filePath)}
          >
            <img
              className="sidebar-thumbnail"
              src={`/api/thumbnail?path=${encodeURIComponent(filePath)}`}
              loading="lazy"
              alt={node.name}
            />
            <span className="sidebar-node-label">{node.name}</span>
          </button>
        </li>
      );
    });

  return (
    <aside className="sidebar" aria-label="Directory images">
      <ul className="sidebar-tree">
        {renderNodes(tree, 0, "")}
      </ul>
    </aside>
  );
}
