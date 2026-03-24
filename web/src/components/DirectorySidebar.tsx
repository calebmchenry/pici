import type { FileEntry } from "../types";

interface DirectorySidebarProps {
  files: FileEntry[];
  currentPath: string | null;
  onSelect: (path: string) => void;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function DirectorySidebar(props: DirectorySidebarProps) {
  return (
    <aside className="sidebar" aria-label="Directory images">
      <ul className="sidebar-list">
        {props.files.map((file) => {
          const isActive = file.path === props.currentPath;
          return (
            <li key={file.path}>
              <button
                type="button"
                className={classNames("sidebar-item", isActive && "sidebar-item-active")}
                aria-pressed={isActive}
                onClick={() => props.onSelect(file.path)}
              >
                <img
                  className="sidebar-thumbnail"
                  src={`/api/image?path=${encodeURIComponent(file.path)}`}
                  alt=""
                  loading="lazy"
                  width={40}
                  height={40}
                />
                <span className="sidebar-filename">{file.name}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </aside>
  );
}
