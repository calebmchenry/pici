import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./app";
import type { Annotation, Meta, SessionInfo } from "./types";

const DEFAULT_META: Meta = {
  image: "sample.png",
  width: 100,
  height: 100,
  storedWidth: 100,
  storedHeight: 100
};
const ANNOTATION_LOAD_WARNING =
  "Existing annotations could not be loaded. The file may be malformed. Editing is disabled to prevent data loss.";
const EMPTY_STATE_HINT = "Click anywhere on the image to place your first marker.";

class ResizeObserverMock {
  observe = vi.fn();
  unobserve = vi.fn();
  disconnect = vi.fn();
}

const DEFAULT_SESSION: SessionInfo = {
  mode: "file",
  initialImage: "sample.png"
};

let mediaQueryListMock: MediaQueryList | null = null;

interface RenderOptions {
  annotations?: Annotation[];
  meta?: Meta;
  session?: SessionInfo;
  annotationsByPath?: Record<string, Annotation[]>;
  metaByPath?: Record<string, Meta>;
  metaAnnotationLoadErrorByPath?: Record<string, string>;
  annotationsLoadErrorByPath?: Record<string, string>;
  onPut?: (request: { path: string; annotations: Annotation[]; headers: Headers }) => Response | Promise<Response>;
}

interface Deferred<T> {
  promise: Promise<T>;
  resolve: (value: T | PromiseLike<T>) => void;
  reject: (reason?: unknown) => void;
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json"
    }
  });
}

function setupFetch(options: RenderOptions = {}) {
  const session = options.session ?? DEFAULT_SESSION;

  const metaByPath: Record<string, Meta> = { ...(options.metaByPath ?? {}) };
  if (!metaByPath[session.initialImage]) {
    metaByPath[session.initialImage] = options.meta ?? { ...DEFAULT_META, image: session.initialImage };
  }

  const annotationsByPath: Record<string, Annotation[]> = {};
  for (const [path, values] of Object.entries(options.annotationsByPath ?? {})) {
    annotationsByPath[path] = [...values];
  }
  if (!annotationsByPath[session.initialImage]) {
    annotationsByPath[session.initialImage] = [...(options.annotations ?? [])];
  }
  const metaAnnotationLoadErrorByPath = { ...(options.metaAnnotationLoadErrorByPath ?? {}) };
  const annotationsLoadErrorByPath = { ...(options.annotationsLoadErrorByPath ?? {}) };

  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const requestURL =
      typeof input === "string"
        ? new URL(input, "http://localhost")
        : input instanceof URL
          ? input
          : new URL(input.url, "http://localhost");
    const url = requestURL.pathname;
    const selectedPath = requestURL.searchParams.get("path") ?? session.initialImage;
    const method = init?.method ?? "GET";

    if (url === "/api/session" && method === "GET") {
      return jsonResponse(session);
    }

    if (url === "/api/meta" && method === "GET") {
      const metaResponse = metaByPath[selectedPath] ?? { ...DEFAULT_META, image: selectedPath };
      const annotationLoadError = metaAnnotationLoadErrorByPath[selectedPath];
      if (annotationLoadError) {
        return jsonResponse({
          ...metaResponse,
          annotationLoadError
        });
      }
      return jsonResponse(metaResponse);
    }

    if (url === "/api/annotations" && method === "GET") {
      const annotationLoadError = annotationsLoadErrorByPath[selectedPath];
      if (annotationLoadError) {
        return jsonResponse({
          annotations: [],
          annotationLoadError
        });
      }
      return jsonResponse({ annotations: annotationsByPath[selectedPath] ?? [] });
    }

    if (url === "/api/annotations" && method === "PUT") {
      const payload = JSON.parse(String(init?.body ?? "{}")) as { annotations: Annotation[] };
      const headers = new Headers(init?.headers);
      if (options.onPut) {
        return options.onPut({ path: selectedPath, annotations: payload.annotations, headers });
      }
      if (headers.get("X-PICI-Request") !== "true") {
        return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
      }
      annotationsByPath[selectedPath] = payload.annotations;
      return new Response(null, { status: 204 });
    }

    return jsonResponse({ error: "Not found" }, 404);
  });

  vi.stubGlobal("fetch", fetchMock);
  return { fetchMock };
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

function setupBrowserMocks() {
  vi.stubGlobal("ResizeObserver", ResizeObserverMock);
  class PointerEventMock extends MouseEvent {
    pointerId: number;

    constructor(type: string, params?: MouseEventInit & { pointerId?: number }) {
      super(type, params);
      this.pointerId = params?.pointerId ?? 1;
    }
  }
  vi.stubGlobal("PointerEvent", PointerEventMock);
  vi.stubGlobal(
    "requestAnimationFrame",
    ((callback: FrameRequestCallback) => window.setTimeout(() => callback(performance.now()), 0)) as (
      callback: FrameRequestCallback
    ) => number
  );
  vi.stubGlobal("cancelAnimationFrame", ((id: number) => window.clearTimeout(id)) as (id: number) => void);

  const listeners = new Set<(event: MediaQueryListEvent) => void>();
  const mediaQueryList: MediaQueryList = {
    matches: false,
    media: "(max-width: 960px)",
    onchange: null,
    addEventListener: (_type: string, listener: EventListenerOrEventListenerObject) => {
      if (typeof listener === "function") {
        listeners.add(listener as (event: MediaQueryListEvent) => void);
      }
    },
    removeEventListener: (_type: string, listener: EventListenerOrEventListenerObject) => {
      if (typeof listener === "function") {
        listeners.delete(listener as (event: MediaQueryListEvent) => void);
      }
    },
    addListener: (listener: (event: MediaQueryListEvent) => void) => {
      listeners.add(listener);
    },
    removeListener: (listener: (event: MediaQueryListEvent) => void) => {
      listeners.delete(listener);
    },
    dispatchEvent: (event: Event) => {
      listeners.forEach((listener) => listener(event as MediaQueryListEvent));
      return true;
    }
  };
  mediaQueryListMock = mediaQueryList;
  vi.stubGlobal("matchMedia", vi.fn().mockReturnValue(mediaQueryList));
}

async function renderApp(options: RenderOptions = {}) {
  const api = setupFetch(options);
  render(<App />);
  await screen.findByAltText("Target annotation");
  return api;
}

function getCardByAnnotationId(id: string): HTMLElement {
  const card = document.querySelector(`[data-annotation-id="${id}"]`);
  if (!card) {
    throw new Error(`Card not found for id: ${id}`);
  }
  return card as HTMLElement;
}

function getCardByCommentValue(comment: string): HTMLElement {
  const textarea = screen.getByDisplayValue(comment);
  const card = textarea.closest("article");
  if (!card) {
    throw new Error(`Card not found for comment: ${comment}`);
  }
  return card as HTMLElement;
}

function getFloatingCardLayer(): HTMLElement {
  const layer = document.querySelector(".floating-card-layer");
  if (!layer) {
    throw new Error("Floating card layer not found");
  }
  return layer as HTMLElement;
}

interface ImageRectOptions {
  width?: number;
  height?: number;
  left?: number;
  top?: number;
  canvasWidth?: number;
  canvasHeight?: number;
  canvasLeft?: number;
  canvasTop?: number;
}

function setImageRect(image: HTMLImageElement, options: ImageRectOptions = {}) {
  const width = options.width ?? 100;
  const height = options.height ?? 100;
  const left = options.left ?? 0;
  const top = options.top ?? 0;
  const canvasWidth = options.canvasWidth ?? width + 260;
  const canvasHeight = options.canvasHeight ?? height + 200;
  const canvasLeft = options.canvasLeft ?? 0;
  const canvasTop = options.canvasTop ?? 0;

  Object.defineProperty(image, "offsetWidth", {
    configurable: true,
    get: () => width
  });
  Object.defineProperty(image, "offsetHeight", {
    configurable: true,
    get: () => height
  });

  const viewport = image.closest(".zoom-viewport") as HTMLElement | null;
  if (!viewport) {
    throw new Error("Zoom viewport not found");
  }

  const canvas = image.closest(".image-wrap") as HTMLElement | null;
  if (!canvas) {
    throw new Error("Canvas root not found");
  }

  vi.spyOn(canvas, "getBoundingClientRect").mockReturnValue({
    x: canvasLeft,
    y: canvasTop,
    left: canvasLeft,
    top: canvasTop,
    right: canvasLeft + canvasWidth,
    bottom: canvasTop + canvasHeight,
    width: canvasWidth,
    height: canvasHeight,
    toJSON: () => ({})
  } as DOMRect);

  vi.spyOn(image, "getBoundingClientRect").mockImplementation(() => {
    const stage = image.closest(".image-stage") as HTMLElement | null;
    const transform = stage?.style.transform ?? "";
    const match = /translate\(([-\d.]+)px,\s*([-\d.]+)px\)\s*scale\(([-\d.]+)\)/.exec(transform);
    const panX = match ? Number(match[1]) : 0;
    const panY = match ? Number(match[2]) : 0;
    const scale = match ? Number(match[3]) : 1;
    const renderedWidth = width * scale;
    const renderedHeight = height * scale;

    return {
      x: left + panX,
      y: top + panY,
      left: left + panX,
      top: top + panY,
      right: left + panX + renderedWidth,
      bottom: top + panY + renderedHeight,
      width: renderedWidth,
      height: renderedHeight,
      toJSON: () => ({})
    } as DOMRect;
  });

  vi.spyOn(viewport, "getBoundingClientRect").mockReturnValue({
    x: left,
    y: top,
    left,
    top,
    right: left + width,
    bottom: top + height,
    width,
    height,
    toJSON: () => ({})
  } as DOMRect);
}

function selectedImagePathFromCanvas(): string | null {
  const image = screen.getByAltText("Target annotation") as HTMLImageElement;
  const rawSrc = image.getAttribute("src") ?? "";
  return new URL(rawSrc, "http://localhost").searchParams.get("path");
}

function requestURL(input: RequestInfo | URL): URL {
  if (typeof input === "string") {
    return new URL(input, "http://localhost");
  }
  if (input instanceof URL) {
    return input;
  }
  return new URL(input.url, "http://localhost");
}

describe("App interactions", () => {
  beforeEach(() => {
    setupBrowserMocks();

    Object.defineProperty(HTMLElement.prototype, "scrollIntoView", {
      configurable: true,
      value: vi.fn()
    });

    let counter = 0;
    vi.spyOn(crypto, "getRandomValues").mockImplementation((array: Uint8Array) => {
      counter += 1;
      array[0] = (counter >> 16) & 0xff;
      array[1] = (counter >> 8) & 0xff;
      array[2] = counter & 0xff;
      return array;
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    vi.useRealTimers();
    mediaQueryListMock = null;
    cleanup();
  });

  it("syncs selection between marker and comment card clicks", async () => {
    await renderApp({
      annotations: [
        { id: "a-1", x: 20, y: 20, comment: "First note" },
        { id: "a-2", x: 70, y: 70, comment: "Second note" }
      ]
    });

    const marker1 = await screen.findByLabelText("Annotation 1");
    const marker2 = screen.getByLabelText("Annotation 2");

    fireEvent.click(marker2);
    await waitFor(() => {
      expect(marker2.className).toContain("marker-selected");
      expect(getCardByCommentValue("Second note").className).toContain("comment-card-selected");
    });

    fireEvent.click(getCardByCommentValue("First note"));
    await waitFor(() => {
      expect(marker1.className).toContain("marker-selected");
      expect(marker2.className).not.toContain("marker-selected");
      expect(getCardByCommentValue("First note").className).toContain("comment-card-selected");
    });
  });

  it("syncs hover between markers and cards", async () => {
    await renderApp({
      annotations: [
        { id: "a-1", x: 20, y: 20, comment: "First note" },
        { id: "a-2", x: 70, y: 70, comment: "Second note" }
      ]
    });

    const marker1 = await screen.findByLabelText("Annotation 1");
    const marker2 = screen.getByLabelText("Annotation 2");

    fireEvent.mouseEnter(marker1);
    await waitFor(() => {
      expect(getCardByCommentValue("First note").className).toContain("comment-card-hovered");
    });

    fireEvent.mouseLeave(marker1);
    await waitFor(() => {
      expect(getCardByCommentValue("First note").className).not.toContain("comment-card-hovered");
    });

    fireEvent.mouseEnter(getCardByCommentValue("Second note"));
    await waitFor(() => {
      expect(marker2.className).toContain("marker-hovered");
    });

    fireEvent.mouseLeave(getCardByCommentValue("Second note"));
    await waitFor(() => {
      expect(marker2.className).not.toContain("marker-hovered");
    });
  });

  it("deletes via icon and removes the card on animation end", async () => {
    await renderApp({
      annotations: [
        { id: "a-1", x: 20, y: 20, comment: "First note" },
        { id: "a-2", x: 70, y: 70, comment: "Second note" }
      ]
    });

    const marker2 = await screen.findByLabelText("Annotation 2");
    fireEvent.click(marker2);

    const secondCard = getCardByCommentValue("Second note");
    const deleteButton = secondCard.querySelector<HTMLButtonElement>(".comment-delete");
    if (!deleteButton) {
      throw new Error("Delete button not found");
    }

    fireEvent.click(deleteButton);
    await waitFor(() => {
      expect(secondCard.className).toContain("card-out");
      expect(screen.queryByLabelText("Annotation 2")).toBeNull();
    });

    fireEvent.animationEnd(secondCard, { animationName: "card-out" });
    await waitFor(() => {
      expect(screen.queryByDisplayValue("Second note")).toBeNull();
    });
  });

  it("does not create a duplicate annotation when clicking a marker", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    expect(screen.getAllByRole("textbox")).toHaveLength(1);

    fireEvent.click(marker);

    await waitFor(() => {
      expect(screen.getAllByRole("textbox")).toHaveLength(1);
      expect(screen.getAllByLabelText(/Annotation /)).toHaveLength(1);
    });
  });

  it("stores native coordinates correctly when clicking while zoomed", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);

    fireEvent.click(screen.getByLabelText("Zoom in"));
    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("125%");
    });

    fireEvent.click(image, { clientX: 75, clientY: 75 });

    const marker = await screen.findByLabelText("Annotation 1");
    expect(marker.style.left).toBe("70%");
    expect(marker.style.top).toBe("70%");

    const card = document.querySelector<HTMLElement>("[data-annotation-id]");
    expect(card?.dataset.annotationId).toMatch(/^[0-9a-f]{6}$/);
  });

  it("updates card layout geometry after zoom and image-position changes", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 40, y: 40, comment: "Track me" }]
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 240,
      height: 160,
      left: 180,
      top: 80,
      canvasWidth: 700,
      canvasHeight: 420
    });

    const card = getCardByCommentValue("Track me");
    await waitFor(() => {
      expect(card.style.left).not.toBe("0px");
    });
    const initialLeft = card.style.left;

    fireEvent.click(screen.getByLabelText("Zoom in"));
    await waitFor(() => {
      expect(card.style.left).not.toBe(initialLeft);
    });
    const afterZoomLeft = card.style.left;

    setImageRect(image, {
      width: 240,
      height: 160,
      left: 220,
      top: 110,
      canvasWidth: 700,
      canvasHeight: 420
    });
    fireEvent.load(image);

    await waitFor(() => {
      expect(card.style.left).not.toBe(afterZoomLeft);
    });
  });

  it("renders zoom controls outside the zoom viewport and keeps them functional", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);

    const viewport = document.querySelector(".zoom-viewport");
    const zoomControls = screen.getByRole("group", { name: "Zoom controls" });
    if (!viewport) {
      throw new Error("Zoom viewport not found");
    }

    expect(viewport.contains(zoomControls)).toBe(false);

    fireEvent.click(screen.getByLabelText("Zoom in"));
    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("125%");
    });

    fireEvent.keyDown(document, { key: "=", ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("156%");
    });

    fireEvent.keyDown(document, { key: "0", ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("100%");
    });
  });

  it("places a newly created card outside the rendered image bounds on zoomed images", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 240,
      height: 160,
      left: 180,
      top: 80,
      canvasWidth: 700,
      canvasHeight: 420
    });

    fireEvent.click(screen.getByLabelText("Zoom in"));
    fireEvent.click(image, { clientX: 250, clientY: 150 });
    await screen.findByLabelText("Annotation 1");
    const card = getCardByAnnotationId("000001");

    await waitFor(() => {
      const canvas = image.closest(".image-wrap") as HTMLElement | null;
      if (!canvas) {
        throw new Error("Canvas root not found");
      }

      const cardLeft = Number.parseFloat(card.style.left);
      const imageRect = image.getBoundingClientRect();
      const canvasRect = canvas.getBoundingClientRect();
      const imageRight = imageRect.right - canvasRect.left;
      expect(cardLeft).toBeGreaterThanOrEqual(imageRight + 14);
    });
  });

  it("forces stacked layout on constrained desktop when bounded card layout is impossible", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    await screen.findByDisplayValue("Only note");
    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(image);

    await waitFor(() => {
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
      expect(getCardByCommentValue("Only note").className).toContain("comment-card-stacked");
      expect(screen.queryByRole("group", { name: "Zoom controls" })).toBeNull();
    });
  });

  it("recovers from forced stacked layout when canvas geometry allows bounded placement again", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    await screen.findByDisplayValue("Only note");
    const image = screen.getByAltText("Target annotation") as HTMLImageElement;

    setImageRect(image, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(image);
    await waitFor(() => {
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
    });

    setImageRect(image, {
      width: 120,
      height: 120,
      left: 120,
      top: 60,
      canvasWidth: 520,
      canvasHeight: 360
    });
    fireEvent.load(image);

    await waitFor(() => {
      expect(getFloatingCardLayer().className).not.toContain("floating-card-layer-stacked");
      expect(getCardByCommentValue("Only note").className).not.toContain("comment-card-stacked");
      expect(screen.getByRole("group", { name: "Zoom controls" })).toBeTruthy();
    });
  });

  it("hides zoom controls in forced stacked mode and shows them again after recovery", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    await screen.findByDisplayValue("Only note");
    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 120,
      height: 120,
      left: 120,
      top: 60,
      canvasWidth: 520,
      canvasHeight: 360
    });
    fireEvent.load(image);

    await waitFor(() => {
      expect(screen.getByRole("group", { name: "Zoom controls" })).toBeTruthy();
    });

    setImageRect(image, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(image);
    await waitFor(() => {
      expect(screen.queryByRole("group", { name: "Zoom controls" })).toBeNull();
    });

    setImageRect(image, {
      width: 120,
      height: 120,
      left: 120,
      top: 60,
      canvasWidth: 520,
      canvasHeight: 360
    });
    fireEvent.load(image);
    await waitFor(() => {
      expect(screen.getByRole("group", { name: "Zoom controls" })).toBeTruthy();
    });
  });

  it("keeps forced stacked mode stable when all annotations are removed", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    await screen.findByDisplayValue("Only note");
    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(image);

    await waitFor(() => {
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
    });

    const card = getCardByCommentValue("Only note");
    const deleteButton = card.querySelector<HTMLButtonElement>(".comment-delete");
    if (!deleteButton) {
      throw new Error("Delete button not found");
    }

    fireEvent.click(deleteButton);
    fireEvent.animationEnd(card, { animationName: "card-out" });

    await waitFor(() => {
      expect(screen.queryAllByRole("textbox")).toHaveLength(0);
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
    });
  });

  it("keeps marker hide behavior correct across forced-stacked and recovery transitions", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    fireEvent.click(screen.getByLabelText("Hide comments"));
    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1").className).toContain("marker-selected");
      expect(screen.getByDisplayValue("Only note")).toBeTruthy();
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(image);
    await waitFor(() => {
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
    });

    setImageRect(image, {
      width: 120,
      height: 120,
      left: 120,
      top: 60,
      canvasWidth: 520,
      canvasHeight: 360
    });
    fireEvent.load(image);
    await waitFor(() => {
      expect(getFloatingCardLayer().className).not.toContain("floating-card-layer-stacked");
      expect(screen.getByLabelText("Annotation 1").className).toContain("marker-selected");
    });

    fireEvent.keyDown(document, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
      expect(screen.queryByDisplayValue("Only note")).toBeNull();
    });
  });

  it("Escape deletes a pending annotation placement immediately", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 25, clientY: 50 });

    await screen.findByLabelText("Annotation 1");
    fireEvent.keyDown(document, { key: "Escape" });

    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
      expect(screen.queryAllByRole("textbox")).toHaveLength(0);
    });
  });

  it("replaces a previous empty pending annotation when adding another", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);

    fireEvent.click(image, { clientX: 10, clientY: 10 });
    await screen.findByLabelText("Annotation 1");
    expect(getCardByAnnotationId("000001")).toBeTruthy();

    fireEvent.click(image, { clientX: 60, clientY: 60 });

    await waitFor(() => {
      expect(screen.getAllByLabelText(/Annotation /)).toHaveLength(1);
      expect(document.querySelector('[data-annotation-id="000001"]')).toBeNull();
      expect(document.querySelector('[data-annotation-id="000002"]')).toBeTruthy();
    });
  });

  it("Escape clears selection when there is no pending annotation", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Existing note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    await waitFor(() => {
      expect(marker.className).toContain("marker-selected");
    });

    const textarea = screen.getByDisplayValue("Existing note");
    textarea.focus();
    fireEvent.keyDown(document, { key: "Escape" });

    await waitFor(() => {
      expect(marker.className).not.toContain("marker-selected");
      expect(screen.getByLabelText("Annotation 1")).toBeTruthy();
    });
  });

  it("Delete and Backspace remove selected annotations", async () => {
    await renderApp({
      annotations: [
        { id: "a-1", x: 20, y: 20, comment: "First note" },
        { id: "a-2", x: 70, y: 70, comment: "Second note" }
      ]
    });

    const marker1 = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker1);
    const firstCard = getCardByCommentValue("First note");
    fireEvent.keyDown(document, { key: "Delete" });

    await waitFor(() => {
      expect(firstCard.className).toContain("card-out");
      expect(screen.queryByLabelText("Annotation 1")).toBeTruthy();
    });
    fireEvent.animationEnd(firstCard, { animationName: "card-out" });

    await waitFor(() => {
      expect(screen.queryByDisplayValue("First note")).toBeNull();
      expect(screen.getByDisplayValue("Second note")).toBeTruthy();
      expect(screen.getAllByLabelText(/Annotation /)).toHaveLength(1);
    });

    const remainingMarker = screen.getByLabelText("Annotation 1");
    fireEvent.click(remainingMarker);
    const remainingCard = getCardByCommentValue("Second note");
    fireEvent.keyDown(document, { key: "Backspace" });

    await waitFor(() => {
      expect(remainingCard.className).toContain("card-out");
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
    });
    fireEvent.animationEnd(remainingCard, { animationName: "card-out" });

    await waitFor(() => {
      expect(screen.queryAllByRole("textbox")).toHaveLength(0);
    });
  });

  it("does not run Delete, Backspace, or Arrow shortcuts while textarea is focused", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 10, y: 10, comment: "Editable note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    const initialLeft = marker.style.left;

    const textarea = screen.getByDisplayValue("Editable note");
    textarea.focus();
    fireEvent.keyDown(document, { key: "Delete" });
    fireEvent.keyDown(document, { key: "Backspace" });
    fireEvent.keyDown(document, { key: "ArrowRight" });

    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1")).toBeTruthy();
      expect(marker.style.left).toBe(initialLeft);
      expect(screen.getByDisplayValue("Editable note")).toBeTruthy();
    });
  });

  it("nudges selected markers with arrow keys and triggers autosave", async () => {
    vi.useFakeTimers();
    const { fetchMock } = await renderApp({
      annotations: [{ id: "a-1", x: 10, y: 10, comment: "Move me" }]
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(screen.getByLabelText("Zoom in"));

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    fireEvent.keyDown(document, { key: "ArrowRight" });

    await waitFor(() => {
      expect(marker.style.left).toBe("11%");
    });

    await vi.advanceTimersByTimeAsync(900);

    const putCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === "PUT");
    expect(putCalls.length).toBe(1);
    const payload = JSON.parse(String(putCalls[0][1]?.body)) as { annotations: Annotation[] };
    expect(payload.annotations[0]).toMatchObject({ id: "a-1", x: 11, y: 10 });
  });

  it("supports Ctrl+Z/Ctrl+Shift+Z undo and redo for add actions", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);

    fireEvent.click(image, { clientX: 45, clientY: 45 });
    await screen.findByLabelText("Annotation 1");

    fireEvent.keyDown(document, { key: "z", ctrlKey: true });
    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
      expect(screen.queryAllByRole("textbox")).toHaveLength(0);
    });

    fireEvent.keyDown(document, { key: "Z", ctrlKey: true, shiftKey: true });
    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1")).toBeTruthy();
      expect(screen.getAllByRole("textbox")).toHaveLength(1);
    });
  });

  it("does not undo comment changes until the history debounce elapses", async () => {
    vi.useFakeTimers();
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Initial note" }]
    });

    const textarea = (await screen.findByDisplayValue("Initial note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Updated note" } });
    await waitFor(() => {
      expect(screen.getByDisplayValue("Updated note")).toBeTruthy();
    });

    fireEvent.keyDown(document, { key: "z", ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByDisplayValue("Updated note")).toBeTruthy();
    });

    await vi.advanceTimersByTimeAsync(600);
    fireEvent.keyDown(document, { key: "z", ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByDisplayValue("Initial note")).toBeTruthy();
    });
  });

  it("hides settled cards and markers when comments are hidden", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);

    await screen.findByLabelText("Annotation 1");
    expect(screen.getByDisplayValue("Only note")).toBeTruthy();

    fireEvent.click(screen.getByLabelText("Hide comments"));

    await waitFor(() => {
      expect(screen.getByLabelText("Show comments").getAttribute("aria-pressed")).toBe("false");
      expect(screen.queryByDisplayValue("Only note")).toBeNull();
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
    });
  });

  it("keeps the active marker and card visible while comments are hidden", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    fireEvent.click(screen.getByLabelText("Hide comments"));

    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1").className).toContain("marker-selected");
      expect(screen.getByDisplayValue("Only note")).toBeTruthy();
    });
  });

  it("hides the active marker and card after Escape when comments stay hidden", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    fireEvent.click(await screen.findByLabelText("Annotation 1"));
    fireEvent.click(screen.getByLabelText("Hide comments"));

    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1")).toBeTruthy();
      expect(screen.getByDisplayValue("Only note")).toBeTruthy();
    });

    fireEvent.keyDown(document, { key: "Escape" });

    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
      expect(screen.queryByDisplayValue("Only note")).toBeNull();
    });
  });

  it("keeps pending placement visible while hidden and hidden markers do not intercept clicks", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Settled note" }]
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(screen.getByLabelText("Hide comments"));

    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
      expect(screen.queryByDisplayValue("Settled note")).toBeNull();
    });

    fireEvent.click(image, { clientX: 60, clientY: 60 });

    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 2")).toBeTruthy();
      expect(screen.getAllByRole("textbox")).toHaveLength(1);
    });

    fireEvent.keyDown(document, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 2")).toBeNull();
      expect(screen.queryAllByRole("textbox")).toHaveLength(0);
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
    });
  });

  it("applies and clears the marker pulse class lifecycle", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 30, clientY: 30 });

    const marker = await screen.findByLabelText("Annotation 1");
    expect(marker.className).toContain("marker-new");

    fireEvent.animationEnd(marker, { animationName: "marker-pulse" });
    await waitFor(() => {
      expect(screen.getByLabelText("Annotation 1").className).not.toContain("marker-new");
    });
  });

  it("applies card entry and exit classes, then removes exiting card on animation end", async () => {
    await renderApp({ annotations: [] });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 45, clientY: 45 });

    const enteredCard = getCardByAnnotationId("000001");
    expect(enteredCard.className).toContain("card-in");
    fireEvent.animationEnd(enteredCard, { animationName: "card-in" });
    await waitFor(() => {
      expect(getCardByAnnotationId("000001").className).not.toContain("card-in");
    });

    const deleteButton = getCardByAnnotationId("000001").querySelector<HTMLButtonElement>(
      ".comment-delete"
    );
    if (!deleteButton) {
      throw new Error("Delete button not found");
    }

    fireEvent.click(deleteButton);
    const exitingCard = getCardByAnnotationId("000001");
    expect(exitingCard.className).toContain("card-out");

    fireEvent.animationEnd(exitingCard, { animationName: "card-out" });
    await waitFor(() => {
      expect(document.querySelector('[data-annotation-id="000001"]')).toBeNull();
    });
  });

  it("shows an empty-state hint before first annotation and hides it after", async () => {
    await renderApp({ annotations: [] });

    expect(screen.getByText(EMPTY_STATE_HINT)).toBeTruthy();

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 20, clientY: 20 });

    await waitFor(() => {
      expect(screen.queryByText(EMPTY_STATE_HINT)).toBeNull();
    });
  });

  it("keeps stacked/mobile layout behavior after the card refactor", async () => {
    if (!mediaQueryListMock) {
      throw new Error("Media query mock unavailable");
    }
    const media = mediaQueryListMock as { matches: boolean };
    media.matches = true;

    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Stacked note" }]
    });

    const layer = document.querySelector(".floating-card-layer");
    if (!layer) {
      throw new Error("Floating card layer not found");
    }

    expect(layer.className).toContain("floating-card-layer-stacked");
    expect(getCardByCommentValue("Stacked note").className).toContain("comment-card-stacked");
    expect(screen.queryByRole("group", { name: "Zoom controls" })).toBeNull();
  });

  it("shows the directory sidebar in directory mode", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      }
    });

    expect(screen.getByLabelText("Directory images")).toBeTruthy();
    expect(screen.getByRole("button", { name: "alpha.png" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "bravo.png" })).toBeTruthy();
  });

  it("keeps the active nested directory image visible after selection changes", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "sub/bravo.png" },
          { name: "charlie.png", path: "sub/deep/charlie.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "sub/bravo.png": { ...DEFAULT_META, image: "sub/bravo.png" },
        "sub/deep/charlie.png": { ...DEFAULT_META, image: "sub/deep/charlie.png" }
      }
    });

    fireEvent.click(screen.getByRole("button", { name: "sub" }));
    fireEvent.click(screen.getByRole("button", { name: "deep" }));
    fireEvent.click(screen.getByRole("button", { name: "charlie.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("sub/deep/charlie.png");
    });

    fireEvent.click(screen.getByRole("button", { name: "sub" }));
    fireEvent.keyDown(screen.getByRole("button", { name: "deep" }), { key: "ArrowLeft" });

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "sub" }).getAttribute("aria-expanded")).toBe("true");
      expect(screen.getByRole("button", { name: "deep" }).getAttribute("aria-expanded")).toBe("true");
      expect(screen.getByRole("button", { name: "charlie.png" }).getAttribute("aria-pressed")).toBe("true");
    });
  });

  it("hides the directory sidebar in file mode", async () => {
    await renderApp({
      session: {
        mode: "file",
        initialImage: "sample.png"
      }
    });

    expect(screen.queryByLabelText("Directory images")).toBeNull();
  });

  it("renders image with warning when annotations cannot be parsed", async () => {
    await renderApp({
      metaAnnotationLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      },
      annotationsLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      }
    });

    expect(screen.getByAltText("Target annotation")).toBeTruthy();
    expect(screen.getByText(ANNOTATION_LOAD_WARNING)).toBeTruthy();
    expect(screen.queryByText("Unable to load image data")).toBeNull();

    const enabledInputs = screen
      .queryAllByPlaceholderText("Add a comment")
      .filter((element) => !(element as HTMLTextAreaElement).disabled);
    expect(enabledInputs).toHaveLength(0);
  });

  it("hides empty-state hint and crosshair while annotation recovery is active", async () => {
    await renderApp({
      annotations: [],
      metaAnnotationLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      },
      annotationsLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      }
    });

    expect(screen.getByText(ANNOTATION_LOAD_WARNING)).toBeTruthy();
    expect(screen.queryByText(EMPTY_STATE_HINT)).toBeNull();

    const viewport = document.querySelector(".zoom-viewport");
    if (!viewport) {
      throw new Error("Zoom viewport not found");
    }
    expect(viewport.className).not.toContain("zoom-cursor-crosshair");
  });

  it("hides empty-state hint when the image becomes unavailable", async () => {
    await renderApp({ annotations: [] });
    expect(screen.getByText(EMPTY_STATE_HINT)).toBeTruthy();

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    fireEvent.error(image);

    await waitFor(() => {
      expect(screen.getByText("Image unavailable")).toBeTruthy();
      expect(screen.queryByText(EMPTY_STATE_HINT)).toBeNull();
      const viewport = document.querySelector(".zoom-viewport");
      if (!viewport) {
        throw new Error("Zoom viewport not found");
      }
      expect(viewport.className).not.toContain("zoom-cursor-crosshair");
    });
  });

  it("disables all editing while annotationLoadError is present", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Locked note" }],
      metaAnnotationLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      }
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    const textarea = screen.getByDisplayValue("Locked note") as HTMLTextAreaElement;
    const deleteButton = screen.getByLabelText("Delete annotation") as HTMLButtonElement;
    const marker = screen.getByLabelText("Annotation 1");
    const initialLeft = marker.style.left;
    expect(textarea.disabled).toBe(true);
    expect(deleteButton.disabled).toBe(true);

    fireEvent.click(image, { clientX: 75, clientY: 75 });
    fireEvent.click(marker);
    fireEvent.keyDown(document, { key: "Delete" });
    fireEvent.keyDown(document, { key: "Backspace" });
    fireEvent.keyDown(document, { key: "ArrowRight" });

    await waitFor(() => {
      expect(document.querySelectorAll("[data-annotation-id]").length).toBe(1);
      expect(marker.style.left).toBe(initialLeft);
      const locked = screen.getByDisplayValue("Locked note") as HTMLTextAreaElement;
      expect(locked.disabled).toBe(true);
    });
  });

  it("does not fire PUT while annotationLoadError is present", async () => {
    vi.useFakeTimers();
    const { fetchMock } = await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Locked note" }],
      metaAnnotationLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      }
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 80, clientY: 80 });
    fireEvent.click(screen.getByLabelText("Annotation 1"));
    fireEvent.keyDown(document, { key: "ArrowRight" });

    await vi.advanceTimersByTimeAsync(1200);

    const putCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === "PUT");
    expect(putCalls).toHaveLength(0);
  });

  it("stale dimension warning hidden during annotation recovery", async () => {
    await renderApp({
      meta: {
        ...DEFAULT_META,
        storedWidth: 0,
        storedHeight: 0
      },
      metaAnnotationLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      },
      annotationsLoadErrorByPath: {
        "sample.png": "parse annotation file: unexpected EOF"
      }
    });

    expect(screen.getByText(ANNOTATION_LOAD_WARNING)).toBeTruthy();
    expect(screen.queryByText(/Marker placement may look different\./)).toBeNull();
  });

  it("clears warning after switching to healthy image", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [],
        "bravo.png": [{ id: "b-1", x: 20, y: 20, comment: "Bravo note" }]
      },
      metaAnnotationLoadErrorByPath: {
        "alpha.png": "parse annotation file: unexpected EOF"
      },
      annotationsLoadErrorByPath: {
        "alpha.png": "parse annotation file: unexpected EOF"
      }
    });

    expect(screen.getByText(ANNOTATION_LOAD_WARNING)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    const bravoTextarea = (await screen.findByDisplayValue("Bravo note")) as HTMLTextAreaElement;
    await waitFor(() => {
      expect(screen.queryByText(ANNOTATION_LOAD_WARNING)).toBeNull();
      expect(bravoTextarea.disabled).toBe(false);
    });
  });

  it("missing annotation file does not trigger warning", async () => {
    await renderApp();

    expect(screen.queryByText(ANNOTATION_LOAD_WARNING)).toBeNull();

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(image, { clientX: 30, clientY: 30 });

    await waitFor(() => {
      expect(document.querySelectorAll("[data-annotation-id]").length).toBe(1);
    });
  });

  it("switching images resets state and reloads per-image data", async () => {
    const { fetchMock } = await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      }
    });

    await screen.findByDisplayValue("Alpha note");
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(screen.queryByDisplayValue("Alpha note")).toBeNull();
      expect(screen.getByText(EMPTY_STATE_HINT)).toBeTruthy();
    });

    const requestedMetaPaths = fetchMock.mock.calls
      .filter((call) => {
        const input = call[0];
        const url =
          typeof input === "string"
            ? new URL(input, "http://localhost")
            : input instanceof URL
              ? input
              : new URL(input.url, "http://localhost");
        const method = call[1]?.method ?? "GET";
        return method === "GET" && url.pathname === "/api/meta";
      })
      .map((call) => {
        const input = call[0];
        const url =
          typeof input === "string"
            ? new URL(input, "http://localhost")
            : input instanceof URL
              ? input
              : new URL(input.url, "http://localhost");
        return url.searchParams.get("path");
      });

    expect(requestedMetaPaths).toContain("bravo.png");
  });

  it("switching images resets zoom to fit", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      }
    });

    const image = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(image);
    fireEvent.click(screen.getByLabelText("Zoom in"));

    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("125%");
    });

    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(screen.getByLabelText("Reset zoom").textContent).toBe("100%");
    });
  });

  it("switching images clears forced stacked mode and retries layout on the new image", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": [{ id: "b-1", x: 30, y: 30, comment: "Bravo note" }]
      }
    });

    await screen.findByDisplayValue("Alpha note");
    const alphaImage = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(alphaImage, {
      width: 100,
      height: 100,
      left: 0,
      top: 0,
      canvasWidth: 100,
      canvasHeight: 100
    });
    fireEvent.load(alphaImage);

    await waitFor(() => {
      expect(getFloatingCardLayer().className).toContain("floating-card-layer-stacked");
    });

    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));
    await screen.findByDisplayValue("Bravo note");

    const bravoImage = screen.getByAltText("Target annotation") as HTMLImageElement;
    setImageRect(bravoImage, {
      width: 120,
      height: 120,
      left: 120,
      top: 60,
      canvasWidth: 520,
      canvasHeight: 360
    });
    fireEvent.load(bravoImage);

    await waitFor(() => {
      expect(getFloatingCardLayer().className).not.toContain("floating-card-layer-stacked");
      expect(screen.getByRole("group", { name: "Zoom controls" })).toBeTruthy();
    });
  });

  it("switches to the next directory image with ]", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" },
          { name: "charlie.png", path: "charlie.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" },
        "charlie.png": { ...DEFAULT_META, image: "charlie.png" }
      }
    });

    fireEvent.keyDown(document, { key: "]" });
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });
  });

  it("uses flush-before-switch for ] navigation when dirty", async () => {
    const { fetchMock } = await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha updated" } });
    fireEvent.keyDown(document, { key: "]" });

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });

    const putCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === "PUT");
    expect(putCalls).toHaveLength(1);
    expect(requestURL(putCalls[0][0]).searchParams.get("path")).toBe("alpha.png");
  });

  it("switches to the previous directory image with [", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "bravo.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" },
          { name: "charlie.png", path: "charlie.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" },
        "charlie.png": { ...DEFAULT_META, image: "charlie.png" }
      }
    });

    fireEvent.keyDown(document, { key: "[" });
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
    });
  });

  it("does not wrap at directory boundaries for [ and ]", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      }
    });

    fireEvent.keyDown(document, { key: "[" });
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
    });

    fireEvent.keyDown(document, { key: "]" });
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });

    fireEvent.keyDown(document, { key: "]" });
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });
  });

  it("suppresses [ and ] navigation while textarea is focused", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    textarea.focus();
    fireEvent.keyDown(document, { key: "]" });

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByDisplayValue("Alpha note")).toBeTruthy();
    });
  });

  it("does not navigate with [ or ] in single-file mode", async () => {
    await renderApp({
      session: {
        mode: "file",
        initialImage: "sample.png"
      }
    });

    fireEvent.keyDown(document, { key: "]" });
    fireEvent.keyDown(document, { key: "[" });

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("sample.png");
    });
  });

  it("flushes pending autosave before switching images", async () => {
    const { fetchMock } = await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });

    const putCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === "PUT");
    expect(putCalls.length).toBe(1);

    const putURL = requestURL(putCalls[0][0]);
    expect(putURL.pathname).toBe("/api/annotations");
    expect(putURL.searchParams.get("path")).toBe("alpha.png");
  });

  it("in-flight save + image switch preserves the latest edits before navigation", async () => {
    vi.useFakeTimers();
    const firstSave = createDeferred<Response>();
    const putRequests: Array<{ path: string; annotations: Annotation[] }> = [];

    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ annotations, path, headers }) => {
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        putRequests.push({
          path,
          annotations: annotations.map((annotation) => ({ ...annotation }))
        });
        if (putRequests.length === 1) {
          return firstSave.promise;
        }
        return new Response(null, { status: 204 });
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha edit 1" } });
    await vi.advanceTimersByTimeAsync(900);

    expect(putRequests).toHaveLength(1);
    expect(putRequests[0]?.path).toBe("alpha.png");
    expect(putRequests[0]?.annotations[0]?.comment).toBe("Alpha edit 1");

    fireEvent.input(textarea, { target: { value: "Alpha edit 2" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    expect(selectedImagePathFromCanvas()).toBe("alpha.png");
    expect(putRequests).toHaveLength(1);

    firstSave.resolve(new Response(null, { status: 204 }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });
    expect(putRequests).toHaveLength(2);
    expect(putRequests[1]?.path).toBe("alpha.png");
    expect(putRequests[1]?.annotations[0]?.comment).toBe("Alpha edit 2");
  });

  it("validation error payload blocks navigation and surfaces field details", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ headers }) => {
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        return jsonResponse(
          {
            errors: [{ field: "annotations[0].x", message: "must be >= 0" }]
          },
          400
        );
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByText("x: must be >= 0")).toBeTruthy();
    });
    expect(screen.queryByText("request failed (400)")).toBeNull();
  });

  it("multiple validation errors show a compact (+N more) summary", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ headers }) => {
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        return jsonResponse(
          {
            errors: [
              { field: "annotations[0].x", message: "must be >= 0" },
              { field: "annotations[0].y", message: "must be >= 0" },
              { field: "annotations[0].comment", message: "must be non-empty" }
            ]
          },
          400
        );
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByText("x: must be >= 0 (+2 more)")).toBeTruthy();
    });
  });

  it("legacy error payload still surfaces the server-provided message", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ headers }) => {
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        return jsonResponse({ error: "disk full" }, 500);
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByText("disk full")).toBeTruthy();
    });
  });

  it("falls back to request status when save errors are not JSON", async () => {
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ headers }) => {
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        return new Response("validation backend unavailable", {
          status: 502,
          headers: {
            "Content-Type": "text/plain"
          }
        });
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByText("request failed (502)")).toBeTruthy();
    });
  });

  it("failed flush blocks navigation and shows retry UI", async () => {
    let putCount = 0;
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ headers }) => {
        putCount += 1;
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        return jsonResponse({ error: "save failed once" }, 500);
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("alpha.png");
      expect(screen.getByText("save failed once")).toBeTruthy();
      expect(screen.getByRole("button", { name: "Retry" })).toBeTruthy();
    });
    expect(putCount).toBe(1);
  });

  it("retry clears save error and then allows switching images", async () => {
    let putCount = 0;
    await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": []
      },
      onPut: ({ annotations, path, headers }) => {
        putCount += 1;
        if (headers.get("X-PICI-Request") !== "true") {
          return jsonResponse({ error: "missing required X-PICI-Request header" }, 403);
        }
        if (putCount === 1) {
          return jsonResponse({ error: "save failed once" }, 500);
        }
        return jsonResponse({ annotations, path }, 200);
      }
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));

    await screen.findByRole("button", { name: "Retry" });
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => {
      expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();
    });

    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("bravo.png");
    });
    expect(putCount).toBe(2);
  });

  it("registers beforeunload while autosave is dirty and removes it once saved", async () => {
    vi.useFakeTimers();
    const addSpy = vi.spyOn(window, "addEventListener");
    const removeSpy = vi.spyOn(window, "removeEventListener");

    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }]
    });

    const textarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(textarea, { target: { value: "Alpha note updated" } });

    await waitFor(() => {
      expect(
        addSpy.mock.calls.some((call) => call[0] === "beforeunload")
      ).toBe(true);
    });

    await vi.advanceTimersByTimeAsync(900);
    await waitFor(() => {
      expect(
        removeSpy.mock.calls.some((call) => call[0] === "beforeunload")
      ).toBe(true);
    });
  });

  it("rapid A→B→C transitions flush each previous dirty image", async () => {
    const { fetchMock } = await renderApp({
      session: {
        mode: "directory",
        initialImage: "alpha.png",
        files: [
          { name: "alpha.png", path: "alpha.png" },
          { name: "bravo.png", path: "bravo.png" },
          { name: "charlie.png", path: "charlie.png" }
        ]
      },
      metaByPath: {
        "alpha.png": { ...DEFAULT_META, image: "alpha.png" },
        "bravo.png": { ...DEFAULT_META, image: "bravo.png" },
        "charlie.png": { ...DEFAULT_META, image: "charlie.png" }
      },
      annotationsByPath: {
        "alpha.png": [{ id: "a-1", x: 20, y: 20, comment: "Alpha note" }],
        "bravo.png": [{ id: "b-1", x: 25, y: 25, comment: "Bravo note" }],
        "charlie.png": []
      }
    });

    const alphaTextarea = (await screen.findByDisplayValue("Alpha note")) as HTMLTextAreaElement;
    fireEvent.input(alphaTextarea, { target: { value: "Alpha updated" } });
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));
    await screen.findByDisplayValue("Bravo note");

    const bravoTextarea = screen.getByDisplayValue("Bravo note") as HTMLTextAreaElement;
    fireEvent.input(bravoTextarea, { target: { value: "Bravo updated" } });
    fireEvent.click(screen.getByRole("button", { name: "charlie.png" }));
    await waitFor(() => {
      expect(selectedImagePathFromCanvas()).toBe("charlie.png");
    });

    const putPaths = fetchMock.mock.calls
      .filter(([, init]) => init?.method === "PUT")
      .map((call) => requestURL(call[0]).searchParams.get("path"));
    expect(putPaths).toEqual(["alpha.png", "bravo.png"]);
  });
});
