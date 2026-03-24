import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./app";
import type { Annotation, Meta } from "./types";

const DEFAULT_META: Meta = {
  image: "sample.png",
  width: 100,
  height: 100,
  storedWidth: 100,
  storedHeight: 100
};

interface RenderOptions {
  annotations?: Annotation[];
  meta?: Meta;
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
  const meta = options.meta ?? DEFAULT_META;
  let annotations = options.annotations ?? [];

  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url =
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.pathname
          : new URL(input.url, "http://localhost").pathname;
    const method = init?.method ?? "GET";

    if (url === "/api/meta" && method === "GET") {
      return jsonResponse(meta);
    }

    if (url === "/api/annotations" && method === "GET") {
      return jsonResponse({ annotations });
    }

    if (url === "/api/annotations" && method === "PUT") {
      const payload = JSON.parse(String(init?.body ?? "{}")) as { annotations: Annotation[] };
      annotations = payload.annotations;
      return new Response(null, { status: 204 });
    }

    return jsonResponse({ error: "Not found" }, 404);
  });

  vi.stubGlobal("fetch", fetchMock);
  return { fetchMock };
}

async function renderApp(options: RenderOptions = {}) {
  const api = setupFetch(options);
  render(<App />);
  await screen.findByText(DEFAULT_META.image);
  return api;
}

function getCardByCommentValue(comment: string): HTMLElement {
  const textarea = screen.getByDisplayValue(comment);
  const card = textarea.closest("article");
  if (!card) {
    throw new Error(`Card not found for comment: ${comment}`);
  }
  return card as HTMLElement;
}

function setImageRect(image: HTMLImageElement, width = 100, height = 100) {
  vi.spyOn(image, "getBoundingClientRect").mockReturnValue({
    x: 0,
    y: 0,
    left: 0,
    top: 0,
    right: width,
    bottom: height,
    width,
    height,
    toJSON: () => ({})
  } as DOMRect);
}

describe("App interactions", () => {
  beforeEach(() => {
    Object.defineProperty(HTMLElement.prototype, "scrollIntoView", {
      configurable: true,
      value: vi.fn()
    });

    let index = 0;
    vi.spyOn(crypto, "randomUUID").mockImplementation(() => {
      index += 1;
      return `generated-${index}`;
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    vi.useRealTimers();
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

  it("deletes via icon and clears stale selection state", async () => {
    await renderApp({
      annotations: [
        { id: "a-1", x: 20, y: 20, comment: "First note" },
        { id: "a-2", x: 70, y: 70, comment: "Second note" }
      ]
    });

    const marker1 = await screen.findByLabelText("Annotation 1");
    const marker2 = screen.getByLabelText("Annotation 2");
    fireEvent.click(marker2);

    const secondCard = getCardByCommentValue("Second note");
    const deleteButton = secondCard.querySelector<HTMLButtonElement>(".comment-delete");
    if (!deleteButton) {
      throw new Error("Delete button not found");
    }

    fireEvent.click(deleteButton);
    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 2")).toBeNull();
      expect(marker1.className).not.toContain("marker-selected");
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

  it("Escape deletes a pending annotation placement", async () => {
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
    fireEvent.keyDown(document, { key: "Delete" });

    await waitFor(() => {
      expect(screen.queryByDisplayValue("First note")).toBeNull();
      expect(screen.getByDisplayValue("Second note")).toBeTruthy();
      expect(screen.getAllByLabelText(/Annotation /)).toHaveLength(1);
    });

    const remainingMarker = screen.getByLabelText("Annotation 1");
    fireEvent.click(remainingMarker);
    fireEvent.keyDown(document, { key: "Backspace" });

    await waitFor(() => {
      expect(screen.queryByLabelText("Annotation 1")).toBeNull();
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
    });
  });

  it("nudges selected markers with arrow keys and triggers autosave", async () => {
    vi.useFakeTimers();
    const { fetchMock } = await renderApp({
      annotations: [{ id: "a-1", x: 10, y: 10, comment: "Move me" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    fireEvent.click(marker);
    fireEvent.keyDown(document, { key: "ArrowRight" });

    await waitFor(() => {
      expect(marker.style.left).toBe("11%");
    });

    await vi.advanceTimersByTimeAsync(850);

    const putCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === "PUT");
    expect(putCalls.length).toBe(1);
    const payload = JSON.parse(String(putCalls[0][1]?.body)) as { annotations: Annotation[] };
    expect(payload.annotations[0]).toMatchObject({ id: "a-1", x: 11, y: 10 });
  });

  it("toggles comment visibility while keeping markers visible", async () => {
    await renderApp({
      annotations: [{ id: "a-1", x: 20, y: 20, comment: "Only note" }]
    });

    const marker = await screen.findByLabelText("Annotation 1");
    const commentCard = getCardByCommentValue("Only note");
    fireEvent.mouseEnter(commentCard);
    await waitFor(() => {
      expect(marker.className).toContain("marker-hovered");
    });

    const toggle = screen.getByLabelText("Hide comments");
    fireEvent.click(toggle);

    await waitFor(() => {
      expect(screen.queryByRole("heading", { name: "Annotations" })).toBeNull();
      expect(screen.getByLabelText("Annotation 1")).toBeTruthy();
      expect(screen.getByLabelText("Show comments").getAttribute("aria-pressed")).toBe("false");
      expect(screen.getByLabelText("Annotation 1").className).not.toContain("marker-hovered");
    });

    const workspace = document.querySelector(".workspace");
    expect(workspace?.className).toContain("workspace--comments-hidden");
  });
});
