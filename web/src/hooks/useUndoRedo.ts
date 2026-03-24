import { useCallback, useEffect, useRef, useState } from "preact/hooks";
import { isEditableElement } from "../lib/isEditableElement";

const DEFAULT_MAX_DEPTH = 50;

interface UseUndoRedoOptions<T> {
  enabled: boolean;
  maxDepth?: number;
  onApply: (state: T) => void;
}

interface History<T> {
  entries: T[];
  index: number;
}

export interface UseUndoRedoResult<T> {
  canUndo: boolean;
  canRedo: boolean;
  push: (state: T) => void;
  reset: (state: T) => void;
  undo: () => void;
  redo: () => void;
}

function cloneState<T>(state: T): T {
  if (typeof structuredClone === "function") {
    return structuredClone(state);
  }
  return JSON.parse(JSON.stringify(state)) as T;
}

function sanitizeMaxDepth(value: number | undefined): number {
  if (value === undefined) {
    return DEFAULT_MAX_DEPTH;
  }
  if (!Number.isFinite(value) || value < 1) {
    return DEFAULT_MAX_DEPTH;
  }
  return Math.floor(value);
}

function canUndo(history: History<unknown>): boolean {
  return history.index > 0;
}

function canRedo(history: History<unknown>): boolean {
  return history.index >= 0 && history.index < history.entries.length - 1;
}

export function useUndoRedo<T>(options: UseUndoRedoOptions<T>): UseUndoRedoResult<T> {
  const { enabled, maxDepth, onApply } = options;
  const [undoAvailable, setUndoAvailable] = useState(false);
  const [redoAvailable, setRedoAvailable] = useState(false);
  const historyRef = useRef<History<T>>({
    entries: [],
    index: -1
  });

  const updateAvailability = useCallback((history: History<T>) => {
    setUndoAvailable(canUndo(history));
    setRedoAvailable(canRedo(history));
  }, []);

  const applyHistory = useCallback(
    (history: History<T>) => {
      historyRef.current = history;
      updateAvailability(history);
    },
    [updateAvailability]
  );

  const push = useCallback(
    (state: T) => {
      const depth = sanitizeMaxDepth(maxDepth);
      const snapshot = cloneState(state);
      const current = historyRef.current;
      let nextEntries = current.entries.slice(0, current.index + 1);
      nextEntries.push(snapshot);
      if (nextEntries.length > depth) {
        nextEntries = nextEntries.slice(nextEntries.length - depth);
      }

      applyHistory({
        entries: nextEntries,
        index: nextEntries.length - 1
      });
    },
    [applyHistory, maxDepth]
  );

  const reset = useCallback(
    (state: T) => {
      applyHistory({
        entries: [cloneState(state)],
        index: 0
      });
    },
    [applyHistory]
  );

  const undo = useCallback(() => {
    const current = historyRef.current;
    if (!canUndo(current)) {
      return;
    }

    const next = {
      entries: current.entries,
      index: current.index - 1
    };
    applyHistory(next);
    onApply(cloneState(next.entries[next.index]));
  }, [applyHistory, onApply]);

  const redo = useCallback(() => {
    const current = historyRef.current;
    if (!canRedo(current)) {
      return;
    }

    const next = {
      entries: current.entries,
      index: current.index + 1
    };
    applyHistory(next);
    onApply(cloneState(next.entries[next.index]));
  }, [applyHistory, onApply]);

  useEffect(() => {
    if (!enabled || typeof document === "undefined") {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (!(event.ctrlKey || event.metaKey) || event.altKey) {
        return;
      }

      if (event.key.toLowerCase() !== "z") {
        return;
      }

      if (isEditableElement(document.activeElement)) {
        return;
      }

      const history = historyRef.current;
      if (event.shiftKey) {
        if (!canRedo(history)) {
          return;
        }
        event.preventDefault();
        redo();
      } else {
        if (!canUndo(history)) {
          return;
        }
        event.preventDefault();
        undo();
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [enabled, redo, undo]);

  return {
    canUndo: undoAvailable,
    canRedo: redoAvailable,
    push,
    reset,
    undo,
    redo
  };
}
