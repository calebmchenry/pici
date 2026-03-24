import { act, cleanup, fireEvent, render } from "@testing-library/preact";
import { h } from "preact";
import { useState } from "preact/hooks";
import { afterEach, describe, expect, it } from "vitest";
import { useUndoRedo } from "./useUndoRedo";
import type { Annotation } from "../types";

interface HarnessController {
  read: () => { annotations: Annotation[]; canUndo: boolean; canRedo: boolean };
  reset: (next: Annotation[]) => void;
  push: (next: Annotation[]) => void;
  undo: () => void;
  redo: () => void;
}

interface HarnessProps {
  enabled?: boolean;
  maxDepth?: number;
}

let controller: HarnessController | null = null;

function annotation(id: string): Annotation {
  return {
    id,
    x: 1,
    y: 1,
    comment: id
  };
}

function snapshotIds(annotations: Annotation[]): string[] {
  return annotations.map((item) => item.id);
}

function Harness(props: HarnessProps) {
  const [annotations, setAnnotations] = useState<Annotation[]>([]);
  const history = useUndoRedo<Annotation[]>({
    enabled: props.enabled ?? true,
    maxDepth: props.maxDepth,
    onApply: (next) => {
      setAnnotations(next);
    }
  });

  controller = {
    read: () => ({
      annotations,
      canUndo: history.canUndo,
      canRedo: history.canRedo
    }),
    reset: (next) => {
      setAnnotations(next);
      history.reset(next);
    },
    push: (next) => {
      setAnnotations(next);
      history.push(next);
    },
    undo: history.undo,
    redo: history.redo
  };

  return h("div");
}

function renderHarness(props: HarnessProps = {}): HarnessController {
  controller = null;
  render(h(Harness, props));
  return {
    read: () => {
      if (!controller) {
        throw new Error("Harness controller was not initialized");
      }
      return controller.read();
    },
    reset: (next) => {
      if (!controller) {
        throw new Error("Harness controller was not initialized");
      }
      controller.reset(next);
    },
    push: (next) => {
      if (!controller) {
        throw new Error("Harness controller was not initialized");
      }
      controller.push(next);
    },
    undo: () => {
      if (!controller) {
        throw new Error("Harness controller was not initialized");
      }
      controller.undo();
    },
    redo: () => {
      if (!controller) {
        throw new Error("Harness controller was not initialized");
      }
      controller.redo();
    }
  };
}

afterEach(() => {
  controller = null;
  cleanup();
});

describe("useUndoRedo", () => {
  it("supports push, undo, and redo", () => {
    const api = renderHarness();

    act(() => {
      api.reset([annotation("a1")]);
      api.push([annotation("a1"), annotation("a2")]);
    });
    expect(snapshotIds(api.read().annotations)).toEqual(["a1", "a2"]);
    expect(api.read().canUndo).toBe(true);

    act(() => {
      api.undo();
    });
    expect(snapshotIds(api.read().annotations)).toEqual(["a1"]);
    expect(api.read().canRedo).toBe(true);

    act(() => {
      api.redo();
    });
    expect(snapshotIds(api.read().annotations)).toEqual(["a1", "a2"]);
  });

  it("undo at history bottom is a no-op", () => {
    const api = renderHarness();

    act(() => {
      api.reset([annotation("a1")]);
      api.undo();
      api.undo();
    });

    expect(snapshotIds(api.read().annotations)).toEqual(["a1"]);
    expect(api.read().canUndo).toBe(false);
  });

  it("redo at history top is a no-op", () => {
    const api = renderHarness();

    act(() => {
      api.reset([annotation("a1")]);
      api.push([annotation("a1"), annotation("a2")]);
      api.redo();
    });

    expect(snapshotIds(api.read().annotations)).toEqual(["a1", "a2"]);
    expect(api.read().canRedo).toBe(false);
  });

  it("push after undo truncates redo history", () => {
    const api = renderHarness();

    act(() => {
      api.reset([annotation("a1")]);
      api.push([annotation("a1"), annotation("a2")]);
      api.push([annotation("a1"), annotation("a2"), annotation("a3")]);
      api.undo();
      api.push([annotation("a1"), annotation("a4")]);
      api.redo();
    });

    expect(snapshotIds(api.read().annotations)).toEqual(["a1", "a4"]);
    expect(api.read().canRedo).toBe(false);
  });

  it("caps history depth", () => {
    const api = renderHarness({ maxDepth: 3 });

    act(() => {
      api.reset([annotation("a0")]);
      api.push([annotation("a1")]);
      api.push([annotation("a2")]);
      api.push([annotation("a3")]);
    });

    act(() => {
      api.undo();
      api.undo();
      api.undo();
    });

    expect(snapshotIds(api.read().annotations)).toEqual(["a1"]);
    expect(api.read().canUndo).toBe(false);
  });

  it("supports Ctrl+Z and Ctrl+Shift+Z keyboard shortcuts", () => {
    const api = renderHarness();

    act(() => {
      api.reset([annotation("a1")]);
      api.push([annotation("a1"), annotation("a2")]);
    });

    fireEvent.keyDown(document, { key: "z", ctrlKey: true });
    expect(snapshotIds(api.read().annotations)).toEqual(["a1"]);

    fireEvent.keyDown(document, { key: "Z", ctrlKey: true, shiftKey: true });
    expect(snapshotIds(api.read().annotations)).toEqual(["a1", "a2"]);
  });
});
