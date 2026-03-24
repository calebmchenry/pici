import { cleanup, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useRef, useState } from "preact/hooks";
import { useZoomPan } from "./useZoomPan";

function Harness() {
  const viewportRef = useRef<HTMLDivElement>(null);
  const zoom = useZoomPan({ enabled: true, editable: true, viewportRef });
  const [suppressed, setSuppressed] = useState("none");

  return (
    <div>
      <div
        data-testid="viewport"
        ref={viewportRef}
        onWheel={zoom.handleWheel}
        onPointerDown={zoom.handlePointerDown}
        onPointerMove={zoom.handlePointerMove}
        onPointerUp={zoom.handlePointerUp}
        onPointerCancel={zoom.handlePointerCancel}
      />
      <div
        data-testid="state"
        data-scale={zoom.scale}
        data-pan-x={zoom.panX}
        data-pan-y={zoom.panY}
      />
      <button
        type="button"
        data-testid="simulate-pan"
        onClick={() => {
          const target = viewportRef.current;
          if (!target) {
            return;
          }

          const baseEvent = {
            pointerId: 1,
            currentTarget: target,
            preventDefault: () => {}
          };
          zoom.handlePointerDown({
            ...baseEvent,
            button: 1,
            clientX: 10,
            clientY: 10
          } as PointerEvent);
          zoom.handlePointerMove({
            ...baseEvent,
            button: 1,
            buttons: 4,
            clientX: 25,
            clientY: 25
          } as PointerEvent);
          zoom.handlePointerUp({
            ...baseEvent,
            button: 1,
            clientX: 25,
            clientY: 25
          } as PointerEvent);
        }}
      >
        simulate-pan
      </button>
      <button
        type="button"
        data-testid="consume"
        onClick={() => {
          setSuppressed(String(zoom.consumeClickSuppression()));
        }}
      >
        consume
      </button>
      <div data-testid="suppressed" data-value={suppressed} />
    </div>
  );
}

function setViewportRect(viewport: HTMLElement, left: number, top: number, width: number, height: number) {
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

function readState() {
  const state = screen.getByTestId("state");
  return {
    scale: Number(state.getAttribute("data-scale")),
    panX: Number(state.getAttribute("data-pan-x")),
    panY: Number(state.getAttribute("data-pan-y"))
  };
}

beforeEach(() => {
  class PointerEventMock extends MouseEvent {
    pointerId: number;

    constructor(type: string, params?: MouseEventInit & { pointerId?: number }) {
      super(type, params);
      this.pointerId = params?.pointerId ?? 1;
    }
  }
  vi.stubGlobal("PointerEvent", PointerEventMock);
});

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  cleanup();
});

describe("useZoomPan", () => {
  it("clamps scale between 0.1 and 10", () => {
    render(<Harness />);

    const viewport = screen.getByTestId("viewport");
    setViewportRect(viewport, 0, 0, 100, 100);

    fireEvent.wheel(viewport, { deltaY: -100000, clientX: 50, clientY: 50, ctrlKey: true });
    expect(readState().scale).toBe(10);

    fireEvent.wheel(viewport, { deltaY: 100000, clientX: 50, clientY: 50, ctrlKey: true });
    expect(readState().scale).toBe(0.1);
  });

  it("keeps the cursor point anchored while wheel-zooming", () => {
    render(<Harness />);

    const viewport = screen.getByTestId("viewport");
    setViewportRect(viewport, 0, 0, 100, 100);

    const cursorX = 75;
    const cursorY = 25;

    fireEvent.wheel(viewport, { deltaY: -250, clientX: cursorX, clientY: cursorY });

    const { scale, panX, panY } = readState();
    const mappedX = (cursorX - panX) / scale;
    const mappedY = (cursorY - panY) / scale;

    expect(scale).toBeCloseTo(1.25, 6);
    expect(mappedX).toBeCloseTo(cursorX, 6);
    expect(mappedY).toBeCloseTo(cursorY, 6);
  });

  it("suppresses the click that follows a pan gesture", () => {
    render(<Harness />);

    fireEvent.click(screen.getByTestId("simulate-pan"));

    fireEvent.click(screen.getByTestId("consume"));
    expect(screen.getByTestId("suppressed").getAttribute("data-value")).toBe("true");

    fireEvent.click(screen.getByTestId("consume"));
    expect(screen.getByTestId("suppressed").getAttribute("data-value")).toBe("false");
  });
});
