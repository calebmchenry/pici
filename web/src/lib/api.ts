import type { Annotation, Meta, SessionInfo } from "../types";

interface ValidationErrorPayload {
  field?: string;
  message?: string;
}

interface ErrorPayload {
  error?: string;
  errors?: ValidationErrorPayload[];
}

interface AnnotationsResponse {
  annotations: Annotation[];
  annotationLoadError?: string;
}

function trimAnnotationPrefix(field: string): string {
  return field.replace(/^annotations\[\d+\]\./, "");
}

function formatValidationError(error: ValidationErrorPayload): string | null {
  const field = typeof error.field === "string" ? trimAnnotationPrefix(error.field) : "";
  const message = typeof error.message === "string" ? error.message : "";
  if (field && message) {
    return `${field}: ${message}`;
  }
  if (message) {
    return message;
  }
  if (field) {
    return field;
  }
  return null;
}

async function parseErrorMessage(response: Response): Promise<string> {
  const fallback = `request failed (${response.status})`;
  try {
    const payload = (await response.json()) as ErrorPayload;
    if (Array.isArray(payload.errors) && payload.errors.length > 0) {
      const first = formatValidationError(payload.errors[0]);
      if (first) {
        const remainder = payload.errors.length - 1;
        if (remainder > 0) {
          return `${first} (+${remainder} more)`;
        }
        return first;
      }
    }
    if (typeof payload.error === "string" && payload.error.length > 0) {
      return payload.error;
    }
  } catch {
    // Keep fallback message when error payload is not JSON.
  }
  return fallback;
}

async function readJSON<T>(response: Response): Promise<T> {
  if (!response.ok) {
    throw new Error(await parseErrorMessage(response));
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
    throw new Error(await parseErrorMessage(response));
  }
}
