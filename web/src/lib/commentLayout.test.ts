import { describe, expect, it } from "vitest";
import { layoutCommentCards, type CardSize, type MarkerAnchor } from "./commentLayout";

function makeSizeMap(ids: string[], size: CardSize): Record<string, CardSize> {
  return ids.reduce<Record<string, CardSize>>((result, id) => {
    result[id] = size;
    return result;
  }, {});
}

describe("layoutCommentCards", () => {
  it("places cards right-and-below by default", () => {
    const anchors: MarkerAnchor[] = [{ id: "a1", x: 40, y: 35 }];
    const placed = layoutCommentCards(
      anchors,
      { a1: { width: 20, height: 12 } },
      { width: 100, height: 100 },
      { minGap: 8 }
    );

    expect(placed.a1.left).toBe(48);
    expect(placed.a1.top).toBe(43);
  });

  it("flips to the left on right overflow", () => {
    const anchors: MarkerAnchor[] = [{ id: "a1", x: 95, y: 35 }];
    const placed = layoutCommentCards(
      anchors,
      { a1: { width: 24, height: 12 } },
      { width: 100, height: 100 },
      { minGap: 8 }
    );

    expect(placed.a1.left).toBe(63);
    expect(placed.a1.top).toBe(43);
  });

  it("shifts upward on bottom overflow", () => {
    const anchors: MarkerAnchor[] = [{ id: "a1", x: 30, y: 96 }];
    const placed = layoutCommentCards(
      anchors,
      { a1: { width: 24, height: 16 } },
      { width: 100, height: 100 },
      { minGap: 8 }
    );

    expect(placed.a1.left).toBe(38);
    expect(placed.a1.top).toBe(72);
  });

  it("clamps on all edges", () => {
    const anchors: MarkerAnchor[] = [
      { id: "left-top", x: -25, y: -20 },
      { id: "right-bottom", x: 250, y: 250 }
    ];
    const placed = layoutCommentCards(
      anchors,
      {
        "left-top": { width: 80, height: 70 },
        "right-bottom": { width: 80, height: 70 }
      },
      { width: 100, height: 100 },
      { minGap: 12 }
    );

    expect(placed["left-top"].left).toBe(0);
    expect(placed["left-top"].top).toBe(0);
    expect(placed["right-bottom"].left).toBe(20);
    expect(placed["right-bottom"].top).toBe(30);
  });

  it("resolves overlap for tightly grouped markers", () => {
    const anchors: MarkerAnchor[] = [
      { id: "a1", x: 40, y: 20 },
      { id: "a2", x: 41, y: 24 },
      { id: "a3", x: 42, y: 28 }
    ];
    const ids = anchors.map((anchor) => anchor.id);
    const placed = layoutCommentCards(anchors, makeSizeMap(ids, { width: 30, height: 20 }), {
      width: 160,
      height: 160
    });

    expect(placed.a2.top).toBeGreaterThanOrEqual(placed.a1.top + placed.a1.height + 12);
    expect(placed.a3.top).toBeGreaterThanOrEqual(placed.a2.top + placed.a2.height + 12);
  });

  it("keeps boundary markers at 0% and 100% within bounds", () => {
    const anchors: MarkerAnchor[] = [
      { id: "zero", x: 0, y: 0 },
      { id: "full", x: 100, y: 100 }
    ];
    const placed = layoutCommentCards(
      anchors,
      {
        zero: { width: 30, height: 20 },
        full: { width: 30, height: 20 }
      },
      { width: 100, height: 100 },
      { minGap: 10 }
    );

    expect(placed.zero.left).toBeGreaterThanOrEqual(0);
    expect(placed.zero.top).toBeGreaterThanOrEqual(0);
    expect(placed.zero.left + placed.zero.width).toBeLessThanOrEqual(100);
    expect(placed.zero.top + placed.zero.height).toBeLessThanOrEqual(100);

    expect(placed.full.left).toBeGreaterThanOrEqual(0);
    expect(placed.full.top).toBeGreaterThanOrEqual(0);
    expect(placed.full.left + placed.full.width).toBeLessThanOrEqual(100);
    expect(placed.full.top + placed.full.height).toBeLessThanOrEqual(100);
  });
});
