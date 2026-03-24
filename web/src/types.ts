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
}

export type SaveStatus = "saved" | "saving" | "error";
