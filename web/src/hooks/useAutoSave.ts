import { useCallback, useEffect, useMemo, useRef, useState } from "preact/hooks";
import { putAnnotations } from "../lib/api";
import type { Annotation, SaveStatus } from "../types";

interface UseAutoSaveOptions {
  enabled: boolean;
  path?: string | null;
  resetKey?: string | null;
}

export interface AutoSaveController {
  status: SaveStatus;
  isDirty: boolean;
  isSaving: boolean;
  errorMessage: string | null;
  flush: () => Promise<boolean>;
  retry: () => Promise<boolean>;
}

const AUTO_SAVE_DEBOUNCE_MS = 800;
const FLUSH_TIMEOUT_MS = 5000;

function saveWithTimeout(snapshot: Annotation[], path: string | undefined): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    const timeoutID = window.setTimeout(() => {
      reject(new Error("save request timed out"));
    }, FLUSH_TIMEOUT_MS);

    void putAnnotations(snapshot, path).then(
      () => {
        window.clearTimeout(timeoutID);
        resolve();
      },
      (error) => {
        window.clearTimeout(timeoutID);
        reject(error);
      }
    );
  });
}

export function useAutoSave(annotations: Annotation[], options: UseAutoSaveOptions): AutoSaveController {
  const [status, setStatus] = useState<SaveStatus>("saved");
  const [isDirty, setIsDirty] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const armedRef = useRef(false);
  const dirtyRef = useRef(false);
  const latestSnapshotRef = useRef<Annotation[]>(annotations);
  const latestPathRef = useRef<string | undefined>(options.path ?? undefined);
  const versionRef = useRef(0);
  const timerRef = useRef<number | null>(null);
  const inFlightRef = useRef<Promise<boolean> | null>(null);
  const enabledRef = useRef(options.enabled);

  enabledRef.current = options.enabled;
  latestSnapshotRef.current = annotations;
  latestPathRef.current = options.path ?? undefined;

  const setDirtyState = useCallback((next: boolean) => {
    dirtyRef.current = next;
    setIsDirty(next);
  }, []);

  const clearPendingSave = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  const saveNow = useCallback(
    async (force: boolean): Promise<boolean> => {
      if (!enabledRef.current) {
        return true;
      }
      if (!force && !dirtyRef.current) {
        return true;
      }

      if (inFlightRef.current) {
        const inFlightResult = await inFlightRef.current;
        if (force && inFlightResult && dirtyRef.current) {
          return saveNow(force);
        }
        return inFlightResult;
      }

      const snapshot = latestSnapshotRef.current.map((annotation) => ({ ...annotation }));
      const snapshotVersion = versionRef.current;
      const savePromise = (async () => {
        setIsSaving(true);
        setStatus("saving");
        setErrorMessage(null);

        try {
          await saveWithTimeout(snapshot, latestPathRef.current);
          if (versionRef.current === snapshotVersion) {
            setDirtyState(false);
            setStatus("saved");
          } else {
            setStatus("saving");
          }
          return true;
        } catch (error) {
          setDirtyState(true);
          setStatus("error");
          setErrorMessage(error instanceof Error ? error.message : "failed to save annotations");
          return false;
        } finally {
          inFlightRef.current = null;
          setIsSaving(false);
        }
      })();

      inFlightRef.current = savePromise;
      return savePromise;
    },
    [setDirtyState]
  );

  const flush = useCallback(async () => {
    clearPendingSave();
    if (!dirtyRef.current && !inFlightRef.current) {
      return true;
    }
    return saveNow(true);
  }, [clearPendingSave, saveNow]);

  const retry = useCallback(async () => {
    clearPendingSave();
    return saveNow(true);
  }, [clearPendingSave, saveNow]);

  useEffect(() => {
    if (dirtyRef.current || inFlightRef.current) {
      return;
    }

    clearPendingSave();
    armedRef.current = false;
    versionRef.current = 0;
    setDirtyState(false);
    setIsSaving(false);
    setStatus("saved");
    setErrorMessage(null);
  }, [clearPendingSave, options.resetKey, setDirtyState]);

  useEffect(() => {
    if (!options.enabled) {
      clearPendingSave();
      armedRef.current = false;
      versionRef.current = 0;
      inFlightRef.current = null;
      setDirtyState(false);
      setIsSaving(false);
      setStatus("saved");
      setErrorMessage(null);
      return;
    }

    if (!armedRef.current) {
      armedRef.current = true;
      return;
    }

    versionRef.current += 1;
    setDirtyState(true);
    setStatus("saving");
    setErrorMessage(null);
    clearPendingSave();
    timerRef.current = window.setTimeout(() => {
      void saveNow(false);
    }, AUTO_SAVE_DEBOUNCE_MS);

    return clearPendingSave;
  }, [annotations, clearPendingSave, options.enabled, options.path, saveNow, setDirtyState]);

  useEffect(() => clearPendingSave, [clearPendingSave]);

  return useMemo(
    () => ({
      status,
      isDirty,
      isSaving,
      errorMessage,
      flush,
      retry
    }),
    [errorMessage, flush, isDirty, isSaving, retry, status]
  );
}
