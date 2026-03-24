import type { Annotation, Meta } from "../types";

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

export async function getMeta(): Promise<Meta> {
  const response = await fetch("/api/meta");
  return readJSON<Meta>(response);
}

export async function getAnnotations(): Promise<AnnotationsResponse> {
  const response = await fetch("/api/annotations");
  return readJSON<AnnotationsResponse>(response);
}

export async function putAnnotations(annotations: Annotation[]): Promise<void> {
  const response = await fetch("/api/annotations", {
    method: "PUT",
    headers: {
      "Content-Type": "application/json"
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
