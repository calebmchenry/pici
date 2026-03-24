import type { Annotation, Meta, SessionInfo } from "../types";

interface ErrorPayload {
  error?: string;
}

interface AnnotationsResponse {
  annotations: Annotation[];
}

async function readJSON<T>(response: Response): Promise<T> {
  if (!response.ok) {
    let errorMessage = `request failed (${response.status})`;
    try {
      const payload = (await response.json()) as ErrorPayload;
      if (payload.error) {
        errorMessage = payload.error;
      }
    } catch {
      // Keep fallback message when error payload is not JSON.
    }
    throw new Error(errorMessage);
  }

  return (await response.json()) as T;
}

function withPath(endpoint: string, path?: string): string {
  if (!path) {
    return endpoint;
  }

  const query = new URLSearchParams({ path });
  return `${endpoint}?${query.toString()}`;
}

export async function getSession(): Promise<SessionInfo> {
  const response = await fetch("/api/session");
  return readJSON<SessionInfo>(response);
}

export async function getMeta(path?: string): Promise<Meta> {
  const response = await fetch(withPath("/api/meta", path));
  return readJSON<Meta>(response);
}

export async function getAnnotations(path?: string): Promise<AnnotationsResponse> {
  const response = await fetch(withPath("/api/annotations", path));
  return readJSON<AnnotationsResponse>(response);
}

export async function putAnnotations(annotations: Annotation[], path?: string): Promise<void> {
  const response = await fetch(withPath("/api/annotations", path), {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      "X-PICI-Request": "true"
    },
    body: JSON.stringify({ annotations })
  });

  if (!response.ok) {
    let errorMessage = `request failed (${response.status})`;
    try {
      const payload = (await response.json()) as ErrorPayload;
      if (payload.error) {
        errorMessage = payload.error;
      }
    } catch {
      // Keep fallback message when error payload is not JSON.
    }
    throw new Error(errorMessage);
  }
}
