import { useCallback, useEffect, useMemo, useRef, useState } from "preact/hooks";
import { buildPathTree } from "../lib/treeUtils";
import type { FileEntry, TreeNode } from "../types";

interface DirectorySidebarProps {
  files: FileEntry[];
  currentPath: string | null;
  onSelect: (path: string) => void;
}

interface VisibleTreeItem {
  key: string;
  kind: "folder" | "file";
  path: string;
  depth: number;
  parentFolderPath: string | null;
}

interface ThumbnailImageProps {
  filePath: string;
  fileName: string;
}

const SIDEBAR_NAVIGATION_KEYS = new Set([
  "ArrowDown",
  "ArrowUp",
  "ArrowRight",
  "ArrowLeft",
  "Home",
  "End",
  "Enter",
  " "
]);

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

function collectVisibleTreeItems(
  nodes: TreeNode[],
  depth: number,
  parentPath: string,
  expandedFolders: Set<string>,
  output: VisibleTreeItem[]
) {
  for (const node of nodes) {
    if (node.children) {
      const folderPath = parentPath ? `${parentPath}/${node.name}` : node.name;
      output.push({
        key: `folder:${folderPath}`,
        kind: "folder",
        path: folderPath,
        depth,
        parentFolderPath: parentPath || null
      });
      if (expandedFolders.has(folderPath)) {
        collectVisibleTreeItems(node.children, depth + 1, folderPath, expandedFolders, output);
      }
      continue;
    }

    const filePath = node.path;
    if (!filePath) {
      continue;
    }

    output.push({
      key: `file:${filePath}`,
      kind: "file",
      path: filePath,
      depth,
      parentFolderPath: parentPath || null
    });
  }
}

function ThumbnailImage(props: ThumbnailImageProps) {
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [props.filePath]);

  if (failed) {
    return (
      <div
        className="sidebar-thumbnail sidebar-thumbnail-fallback"
        aria-hidden="true"
      />
    );
  }

  return (
    <img
      className="sidebar-thumbnail"
      src={`/api/thumbnail?path=${encodeURIComponent(props.filePath)}`}
      loading="lazy"
      alt={props.fileName}
      aria-hidden="true"
      onError={() => setFailed(true)}
    />
  );
}

export function DirectorySidebar(props: DirectorySidebarProps) {
  const tree = useMemo(() => buildPathTree(props.files.map((file) => file.path)), [props.files]);
  const [expandedFolders, setExpandedFolders] = useState<Set<string>>(
    () => new Set(ancestorFolders(props.currentPath))
  );
  const [focusedIndex, setFocusedIndex] = useState(0);
  const itemRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const protectedFolders = useMemo(() => {
    return new Set(ancestorFolders(props.currentPath));
  }, [props.currentPath]);
  const canCollapse = useCallback(
    (folderPath: string) => !protectedFolders.has(folderPath),
    [protectedFolders]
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

  const visibleItems = useMemo(() => {
    const items: VisibleTreeItem[] = [];
    collectVisibleTreeItems(tree, 0, "", expandedFolders, items);
    return items;
  }, [tree, expandedFolders]);

  const itemIndexByKey = useMemo(() => {
    const next = new Map<string, number>();
    visibleItems.forEach((item, index) => {
      next.set(item.key, index);
    });
    return next;
  }, [visibleItems]);

  useEffect(() => {
    itemRefs.current = itemRefs.current.slice(0, visibleItems.length);

    if (visibleItems.length === 0) {
      setFocusedIndex(0);
      return;
    }

    setFocusedIndex((current) => {
      if (current < 0) {
        return 0;
      }
      if (current >= visibleItems.length) {
        return visibleItems.length - 1;
      }
      return current;
    });
  }, [visibleItems]);

  useEffect(() => {
    if (!props.currentPath) {
      return;
    }

    const normalizedCurrentPath = normalizePath(props.currentPath);
    const selectedIndex = visibleItems.findIndex(
      (item) => item.kind === "file" && item.path === normalizedCurrentPath
    );
    if (selectedIndex >= 0) {
      setFocusedIndex(selectedIndex);
    }
  }, [props.currentPath, visibleItems]);

  const setFolderExpanded = useCallback(
    (folderPath: string, expanded: boolean) => {
      setExpandedFolders((current) => {
        const next = new Set(current);
        if (expanded) {
          if (next.has(folderPath)) {
            return current;
          }
          next.add(folderPath);
          return next;
        }

        if (!next.has(folderPath) || !canCollapse(folderPath)) {
          return current;
        }
        next.delete(folderPath);
        return next;
      });
    },
    [canCollapse]
  );

  const toggleFolder = useCallback(
    (folderPath: string) => {
      setExpandedFolders((current) => {
        const next = new Set(current);
        if (next.has(folderPath)) {
          if (!canCollapse(folderPath)) {
            return current;
          }
          next.delete(folderPath);
          return next;
        }
        next.add(folderPath);
        return next;
      });
    },
    [canCollapse]
  );

  const focusItem = useCallback(
    (index: number) => {
      if (visibleItems.length === 0) {
        return;
      }

      const nextIndex = Math.min(Math.max(index, 0), visibleItems.length - 1);
      setFocusedIndex(nextIndex);
      itemRefs.current[nextIndex]?.focus();
    },
    [visibleItems.length]
  );

  const activateItem = useCallback(
    (item: VisibleTreeItem) => {
      if (item.kind === "folder") {
        toggleFolder(item.path);
        return;
      }

      props.onSelect(item.path);
    },
    [props, toggleFolder]
  );

  const handleKeyDown = useCallback(
    (event: KeyboardEvent) => {
      if (!SIDEBAR_NAVIGATION_KEYS.has(event.key)) {
        return;
      }

      let currentIndex = focusedIndex;
      const target = event.target;
      if (target instanceof HTMLElement) {
        const rawIndex = target.getAttribute("data-sidebar-index");
        if (rawIndex !== null) {
          const parsedIndex = Number(rawIndex);
          if (
            Number.isInteger(parsedIndex) &&
            parsedIndex >= 0 &&
            parsedIndex < visibleItems.length
          ) {
            currentIndex = parsedIndex;
            if (parsedIndex !== focusedIndex) {
              setFocusedIndex(parsedIndex);
            }
          }
        }
      }

      const item = visibleItems[currentIndex];
      if (!item) {
        return;
      }

      event.preventDefault();
      event.stopPropagation();

      if (event.key === "ArrowDown") {
        if (currentIndex < visibleItems.length - 1) {
          focusItem(currentIndex + 1);
        }
        return;
      }

      if (event.key === "ArrowUp") {
        if (currentIndex > 0) {
          focusItem(currentIndex - 1);
        }
        return;
      }

      if (event.key === "Home") {
        focusItem(0);
        return;
      }

      if (event.key === "End") {
        focusItem(visibleItems.length - 1);
        return;
      }

      if (event.key === "Enter" || event.key === " ") {
        activateItem(item);
        return;
      }

      if (event.key === "ArrowRight") {
        if (item.kind === "folder" && !expandedFolders.has(item.path)) {
          setFolderExpanded(item.path, true);
        }
        return;
      }

      if (event.key === "ArrowLeft") {
        if (item.kind === "folder" && expandedFolders.has(item.path)) {
          setFolderExpanded(item.path, false);
          return;
        }

        if (item.parentFolderPath) {
          const parentIndex = itemIndexByKey.get(`folder:${item.parentFolderPath}`);
          if (typeof parentIndex === "number") {
            focusItem(parentIndex);
          }
        }
      }
    },
    [
      activateItem,
      expandedFolders,
      focusItem,
      focusedIndex,
      itemIndexByKey,
      setFolderExpanded,
      visibleItems
    ]
  );

  const renderNodes = (nodes: TreeNode[], depth: number, parentPath: string) =>
    nodes.map((node) => {
      const rowStyle = { paddingLeft: `${0.5 + depth * 0.85}rem` };

      if (node.children) {
        const folderPath = parentPath ? `${parentPath}/${node.name}` : node.name;
        const itemKey = `folder:${folderPath}`;
        const itemIndex = itemIndexByKey.get(itemKey);
        if (typeof itemIndex !== "number") {
          return null;
        }
        const expanded = expandedFolders.has(folderPath);
        return (
          <li
            key={itemKey}
            className="sidebar-tree-node"
            role="treeitem"
            aria-expanded={expanded}
            aria-level={depth + 1}
            aria-label={node.name}
          >
            <button
              type="button"
              className="sidebar-folder-button"
              style={rowStyle}
              aria-expanded={expanded}
              data-sidebar-index={itemIndex}
              tabIndex={itemIndex === focusedIndex ? 0 : -1}
              onClick={() => {
                setFocusedIndex(itemIndex);
                toggleFolder(folderPath);
              }}
              onFocus={() => setFocusedIndex(itemIndex)}
              ref={(element) => {
                itemRefs.current[itemIndex] = element;
              }}
            >
              <span className={classNames("sidebar-chevron", expanded && "sidebar-chevron-expanded")} aria-hidden="true" />
              <span className="sidebar-folder-icon" aria-hidden="true" />
              <span className="sidebar-node-label">{node.name}</span>
            </button>
            {expanded ? (
              <ul className="sidebar-tree sidebar-tree-nested" role="group">
                {renderNodes(node.children, depth + 1, folderPath)}
              </ul>
            ) : null}
          </li>
        );
      }

      const filePath = node.path;
      if (!filePath) {
        return null;
      }

      const itemKey = `file:${filePath}`;
      const itemIndex = itemIndexByKey.get(itemKey);
      if (typeof itemIndex !== "number") {
        return null;
      }
      const isActive = filePath === props.currentPath;
      return (
        <li
          key={itemKey}
          className="sidebar-tree-node"
          role="treeitem"
          aria-level={depth + 1}
          aria-selected={isActive}
          aria-label={node.name}
        >
          <button
            type="button"
            className={classNames("sidebar-file-button", isActive && "sidebar-file-button-active")}
            style={rowStyle}
            aria-label={node.name}
            aria-pressed={isActive}
            data-sidebar-index={itemIndex}
            tabIndex={itemIndex === focusedIndex ? 0 : -1}
            onClick={() => {
              setFocusedIndex(itemIndex);
              props.onSelect(filePath);
            }}
            onFocus={() => setFocusedIndex(itemIndex)}
            ref={(element) => {
              itemRefs.current[itemIndex] = element;
            }}
          >
            <ThumbnailImage filePath={filePath} fileName={node.name} />
            <span className="sidebar-node-label">{node.name}</span>
          </button>
        </li>
      );
    });

  return (
    <aside className="sidebar" aria-label="Directory images">
      <ul className="sidebar-tree" role="tree" onKeyDown={handleKeyDown}>
        {renderNodes(tree, 0, "")}
      </ul>
    </aside>
  );
}
