import { describe, expect, it } from "vitest";
import { clickToImageCoords, nudge, screenToImage, type RectLike } from "./coordinates";

describe("screenToImage", () => {
  it("matches clickToImageCoords when scale=1 and pan=0", () => {
    const renderedRect: RectLike = { left: 10, top: 20, width: 200, height: 100 };
    const clickX = 90;
    const clickY = 70;

    const legacy = clickToImageCoords(clickX, clickY, renderedRect, 400, 200);
    const next = screenToImage(clickX, clickY, renderedRect, 1, 0, 0, 400, 200, 200, 100);

    expect(next).toEqual(legacy);
  });

  it("accounts for 2x zoom", () => {
    const point = screenToImage(100, 100, { left: 0, top: 0, width: 200, height: 200 }, 2, 0, 0, 100, 100, 100, 100);

    expect(point).toEqual({ x: 50, y: 50 });
  });

  it("accounts for pan offsets with zoom", () => {
    const point = screenToImage(125, 75, { left: 0, top: 0, width: 200, height: 100 }, 0.5, 100, 50, 200, 100, 200, 100);

    expect(point).toEqual({ x: 50, y: 50 });
  });

  it("round-trips known marker positions", () => {
    const viewport = { left: 10, top: 20, width: 220, height: 170 };
    const scale = 1.5;
    const panX = 30;
    const panY = -20;
    const naturalWidth = 400;
    const naturalHeight = 300;
    const renderedWidth = 200;
    const renderedHeight = 150;

    const nativePoint = { x: 120, y: 90 };
    const stageX = (nativePoint.x / naturalWidth) * renderedWidth;
    const stageY = (nativePoint.y / naturalHeight) * renderedHeight;
    const clientX = viewport.left + panX + stageX * scale;
    const clientY = viewport.top + panY + stageY * scale;

    const result = screenToImage(
      clientX,
      clientY,
      viewport,
      scale,
      panX,
      panY,
      naturalWidth,
      naturalHeight,
      renderedWidth,
      renderedHeight
    );

    expect(result).toEqual(nativePoint);
  });

  it("clamps to the image boundary", () => {
    const point = screenToImage(500, -40, { left: 0, top: 0, width: 100, height: 100 }, 1, 0, 0, 100, 100, 100, 100);

    expect(point).toEqual({ x: 99, y: 0 });
  });
});

describe("nudge", () => {
  it("moves points within bounds", () => {
    expect(nudge(50, 50, 3, -2, 100, 100)).toEqual({ x: 53, y: 48 });
  });

  it("clamps to the left edge", () => {
    expect(nudge(0, 50, -1, 0, 100, 100)).toEqual({ x: 0, y: 50 });
  });

  it("clamps to the right edge", () => {
    expect(nudge(99, 50, 1, 0, 100, 100)).toEqual({ x: 99, y: 50 });
  });

  it("clamps to the top edge", () => {
    expect(nudge(50, 0, 0, -1, 100, 100)).toEqual({ x: 50, y: 0 });
  });

  it("clamps to the bottom edge", () => {
    expect(nudge(50, 99, 0, 1, 100, 100)).toEqual({ x: 50, y: 99 });
  });

  it("clamps coordinates to width-1 and height-1 at boundaries", () => {
    expect(nudge(100, 100, 0, 0, 100, 100)).toEqual({ x: 99, y: 99 });
  });
});
