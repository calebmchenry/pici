export interface Annotation {
  id: string;
  x: number;
  y: number;
  comment: string;
}

export interface Meta {
  image: string;
  width: number;
  height: number;
  storedWidth: number;
  storedHeight: number;
  annotationLoadError?: string;
}

export interface FileEntry {
  name: string;
  path: string;
}

export interface TreeNode {
  name: string;
  path?: string;
  children?: TreeNode[];
}

export interface SessionInfo {
  mode: "file" | "directory";
  initialImage: string;
  files?: FileEntry[];
}

export type SaveStatus = "saved" | "saving" | "error";
