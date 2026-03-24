import { act, cleanup, render, waitFor } from "@testing-library/preact";
import { h } from "preact";
import { useState } from "preact/hooks";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Annotation } from "../types";
import { putAnnotations } from "../lib/api";
import { useAutoSave, type AutoSaveController } from "./useAutoSave";

vi.mock("../lib/api", () => ({
  putAnnotations: vi.fn()
}));

const putAnnotationsMock = vi.mocked(putAnnotations);

interface HarnessController {
  read: () => AutoSaveController;
  setAnnotations: (next: Annotation[]) => void;
  flush: () => Promise<boolean>;
  retry: () => Promise<boolean>;
}

interface Deferred<T> {
  promise: Promise<T>;
  resolve: (value: T | PromiseLike<T>) => void;
  reject: (reason?: unknown) => void;
}

let controller: HarnessController | null = null;

const INITIAL: Annotation[] = [
  {
    id: "a1",
    x: 1,
    y: 2,
    comment: "initial"
  }
];

function Harness() {
  const [annotations, setAnnotations] = useState<Annotation[]>(INITIAL);
  const autoSave = useAutoSave(annotations, {
    enabled: true,
    path: "alpha.png",
    resetKey: "alpha.png"
  });

  controller = {
    read: () => autoSave,
    setAnnotations,
    flush: autoSave.flush,
    retry: autoSave.retry
  };

  return h("div");
}

function getController(): HarnessController {
  if (!controller) {
    throw new Error("harness controller not initialized");
  }
  return controller;
}

function renderHarness(): HarnessController {
  controller = null;
  render(h(Harness));
  return getController();
}

function createDeferred<T>(): Deferred<T> {
  let resolve!: (value: T | PromiseLike<T>) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((innerResolve, innerReject) => {
    resolve = innerResolve;
    reject = innerReject;
  });
  return { promise, resolve, reject };
}

function updateAnnotation(comment: string) {
  act(() => {
    getController().setAnnotations([{ ...INITIAL[0], comment }]);
  });
}

async function flushNow(): Promise<boolean> {
  let result = false;
  await act(async () => {
    result = await getController().flush();
  });
  return result;
}

async function retryNow(): Promise<boolean> {
  let result = false;
  await act(async () => {
    result = await getController().retry();
  });
  return result;
}

afterEach(() => {
  controller = null;
  cleanup();
  vi.useRealTimers();
});

beforeEach(() => {
  putAnnotationsMock.mockReset();
});

describe("useAutoSave", () => {
  it("flush saves immediately and resolves true on success", async () => {
    vi.useFakeTimers();
    putAnnotationsMock.mockResolvedValue(undefined);
    renderHarness();

    updateAnnotation("updated");

    const flushed = await flushNow();
    expect(flushed).toBe(true);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
    expect(putAnnotationsMock).toHaveBeenCalledWith(
      [{ id: "a1", x: 1, y: 2, comment: "updated" }],
      "alpha.png"
    );

    await vi.advanceTimersByTimeAsync(900);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
    expect(getController().read().status).toBe("saved");
    expect(getController().read().isDirty).toBe(false);
  });

  it("flush resolves false on failure and sets error status", async () => {
    putAnnotationsMock.mockRejectedValue(new Error("save failed"));
    renderHarness();

    updateAnnotation("updated");
    const flushed = await flushNow();

    expect(flushed).toBe(false);
    expect(getController().read().status).toBe("error");
    expect(getController().read().isDirty).toBe(true);
    expect(getController().read().errorMessage).toContain("save failed");
  });

  it("retry re-sends latest snapshot and clears error on success", async () => {
    putAnnotationsMock.mockRejectedValueOnce(new Error("temporary failure"));
    putAnnotationsMock.mockResolvedValueOnce(undefined);
    renderHarness();

    updateAnnotation("updated");
    expect(await flushNow()).toBe(false);
    expect(getController().read().status).toBe("error");

    expect(await retryNow()).toBe(true);
    await waitFor(() => {
      expect(getController().read().status).toBe("saved");
      expect(getController().read().isDirty).toBe(false);
      expect(getController().read().errorMessage).toBeNull();
    });
    expect(putAnnotationsMock).toHaveBeenCalledTimes(2);
  });

  it("serializes overlapping flush calls", async () => {
    let resolveSave: (() => void) | null = null;
    putAnnotationsMock.mockImplementation(
      () =>
        new Promise<void>((resolve) => {
          resolveSave = resolve;
        })
    );
    renderHarness();

    updateAnnotation("updated");

    let flushA: Promise<boolean> | null = null;
    let flushB: Promise<boolean> | null = null;
    act(() => {
      const api = getController();
      flushA = api.flush();
      flushB = api.flush();
    });

    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
    if (!resolveSave || !flushA || !flushB) {
      throw new Error("expected in-flight flushes");
    }

    resolveSave();
    const results = await Promise.all([flushA, flushB]);
    expect(results).toEqual([true, true]);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
  });

  it("flush re-saves latest dirty snapshot after an in-flight save completes", async () => {
    vi.useFakeTimers();
    const firstSave = createDeferred<void>();
    putAnnotationsMock
      .mockImplementationOnce(() => firstSave.promise)
      .mockResolvedValueOnce(undefined);
    renderHarness();

    updateAnnotation("updated once");
    await vi.advanceTimersByTimeAsync(900);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
    expect(putAnnotationsMock).toHaveBeenNthCalledWith(
      1,
      [{ id: "a1", x: 1, y: 2, comment: "updated once" }],
      "alpha.png"
    );

    updateAnnotation("updated twice");
    let flushed = false;
    let flushPromise: Promise<boolean> | null = null;
    act(() => {
      flushPromise = getController().flush();
      void flushPromise?.then(() => {
        flushed = true;
      });
    });
    if (!flushPromise) {
      throw new Error("flush promise not initialized");
    }

    await Promise.resolve();
    expect(flushed).toBe(false);

    firstSave.resolve();

    const result = await flushPromise;
    expect(result).toBe(true);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(2);
    expect(putAnnotationsMock).toHaveBeenNthCalledWith(
      2,
      [{ id: "a1", x: 1, y: 2, comment: "updated twice" }],
      "alpha.png"
    );
  });

  it("flush resolves true immediately when there is no dirty state", async () => {
    renderHarness();

    const result = await flushNow();
    expect(result).toBe(true);
    expect(putAnnotationsMock).not.toHaveBeenCalled();
  });

  it("flush awaits in-flight save and does not issue a second request when no new edits exist", async () => {
    vi.useFakeTimers();
    const firstSave = createDeferred<void>();
    putAnnotationsMock.mockImplementation(() => firstSave.promise);
    renderHarness();

    updateAnnotation("updated");
    await vi.advanceTimersByTimeAsync(900);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);

    let flushResolved = false;
    let flushPromise: Promise<boolean> | null = null;
    act(() => {
      flushPromise = getController().flush();
      void flushPromise?.then(() => {
        flushResolved = true;
      });
    });
    if (!flushPromise) {
      throw new Error("flush promise not initialized");
    }

    await Promise.resolve();
    expect(flushResolved).toBe(false);

    firstSave.resolve();

    const result = await flushPromise;
    expect(result).toBe(true);
    expect(putAnnotationsMock).toHaveBeenCalledTimes(1);
  });

  it("flush times out after 5s and resolves false", async () => {
    vi.useFakeTimers();
    putAnnotationsMock.mockImplementation(() => new Promise<void>(() => {}));
    renderHarness();

    updateAnnotation("updated");

    let flushPromise: Promise<boolean> | null = null;
    act(() => {
      flushPromise = getController().flush();
    });
    if (!flushPromise) {
      throw new Error("flush promise not initialized");
    }

    await vi.advanceTimersByTimeAsync(5000);
    const flushed = await flushPromise;
    expect(flushed).toBe(false);
    expect(getController().read().status).toBe("error");
    expect(getController().read().isDirty).toBe(true);
  });
});
