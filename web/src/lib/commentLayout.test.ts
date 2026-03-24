import { describe, expect, it } from "vitest";
import {
  layoutCommentCards,
  type CardSize,
  type CommentLayoutGeometry,
  type MarkerAnchor,
  type PositionedCard
} from "./commentLayout";

function makeSizeMap(ids: string[], size: CardSize): Record<string, CardSize> {
  return ids.reduce<Record<string, CardSize>>((result, id) => {
    result[id] = size;
    return result;
  }, {});
}

function intersectsImage(card: PositionedCard, geometry: CommentLayoutGeometry): boolean {
  const imageRect = geometry.imageRect;
  return (
    card.left < imageRect.left + imageRect.width &&
    card.left + card.width > imageRect.left &&
    card.top < imageRect.top + imageRect.height &&
    card.top + card.height > imageRect.top
  );
}

function isInsideCanvas(card: PositionedCard, geometry: CommentLayoutGeometry): boolean {
  const canvas = geometry.canvasBounds;
  return (
    card.left >= canvas.left &&
    card.top >= canvas.top &&
    card.left + card.width <= canvas.left + canvas.width &&
    card.top + card.height <= canvas.top + canvas.height
  );
}

describe("layoutCommentCards", () => {
  it("positions cards outside the image rect and within the canvas bounds", () => {
    const geometry: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 700, height: 420 },
      imageRect: { left: 170, top: 50, width: 320, height: 320 }
    };
    const anchors: MarkerAnchor[] = [
      { id: "a1", x: 220, y: 110 },
      { id: "a2", x: 350, y: 250 },
      { id: "a3", x: 460, y: 310 }
    ];

    const placed = layoutCommentCards(
      anchors,
      makeSizeMap(
        anchors.map((anchor) => anchor.id),
        { width: 140, height: 84 }
      ),
      geometry,
      { minGap: 12 }
    );

    expect(placed).not.toBeNull();

    for (const anchor of anchors) {
      const card = placed?.[anchor.id];
      expect(card).toBeTruthy();
      if (!card) {
        continue;
      }
      expect(intersectsImage(card, geometry)).toBe(false);
      expect(isInsideCanvas(card, geometry)).toBe(true);
    }
  });

  it("uses fallback order right -> left -> top -> bottom and returns null when no bounded placement exists", () => {
    const cardSize = { width: 42, height: 18 };

    const useLeft: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 260, height: 220 },
      imageRect: { left: 100, top: 40, width: 140, height: 140 }
    };
    const leftLayout = layoutCommentCards(
      [{ id: "a1", x: 160, y: 110 }],
      { a1: cardSize },
      useLeft,
      { minGap: 10 }
    );
    expect(leftLayout).not.toBeNull();
    const leftPlacement = leftLayout?.a1;
    expect(leftPlacement).toBeTruthy();
    if (!leftPlacement) {
      return;
    }
    expect(leftPlacement.left + leftPlacement.width).toBeLessThanOrEqual(useLeft.imageRect.left - 10);

    const useTop: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 240, height: 220 },
      imageRect: { left: 10, top: 110, width: 220, height: 90 }
    };
    const topLayout = layoutCommentCards(
      [{ id: "a1", x: 110, y: 155 }],
      { a1: cardSize },
      useTop,
      { minGap: 10 }
    );
    expect(topLayout).not.toBeNull();
    const topPlacement = topLayout?.a1;
    expect(topPlacement).toBeTruthy();
    if (!topPlacement) {
      return;
    }
    expect(topPlacement.top + topPlacement.height).toBeLessThanOrEqual(useTop.imageRect.top - 10);

    const useBottom: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 240, height: 220 },
      imageRect: { left: 10, top: 10, width: 220, height: 180 }
    };
    const bottomLayout = layoutCommentCards(
      [{ id: "a1", x: 110, y: 100 }],
      { a1: cardSize },
      useBottom,
      { minGap: 10 }
    );
    expect(bottomLayout).not.toBeNull();
    const bottomPlacement = bottomLayout?.a1;
    expect(bottomPlacement).toBeTruthy();
    if (!bottomPlacement) {
      return;
    }
    expect(bottomPlacement.top).toBeGreaterThanOrEqual(useBottom.imageRect.top + useBottom.imageRect.height + 10);

    const stackedGeometry: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 220, height: 140 },
      imageRect: { left: 0, top: 0, width: 220, height: 140 }
    };
    const stackedPlacement = layoutCommentCards(
      [{ id: "a1", x: 110, y: 70 }],
      { a1: { width: 80, height: 40 } },
      stackedGeometry,
      { minGap: 10 }
    );
    expect(stackedPlacement).toBeNull();
  });

  it("returns null when every gutter is too small for cards", () => {
    const geometry: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 420, height: 300 },
      imageRect: { left: 10, top: 10, width: 400, height: 280 }
    };

    const layout = layoutCommentCards(
      [{ id: "a1", x: 200, y: 150 }],
      { a1: { width: 30, height: 30 } },
      geometry,
      { minGap: 14 }
    );

    expect(layout).toBeNull();
  });

  it("returns null for a zero-gutter canvas", () => {
    const geometry: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 300, height: 200 },
      imageRect: { left: 0, top: 0, width: 300, height: 200 }
    };

    const layout = layoutCommentCards(
      [{ id: "a1", x: 150, y: 100 }],
      { a1: { width: 100, height: 60 } },
      geometry,
      { minGap: 12 }
    );

    expect(layout).toBeNull();
  });

  it("stacks clustered markers vertically in the same gutter", () => {
    const geometry: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 720, height: 420 },
      imageRect: { left: 150, top: 40, width: 360, height: 320 }
    };
    const anchors: MarkerAnchor[] = [
      { id: "a1", x: 500, y: 120 },
      { id: "a2", x: 502, y: 126 },
      { id: "a3", x: 504, y: 132 }
    ];

    const placed = layoutCommentCards(
      anchors,
      makeSizeMap(
        anchors.map((anchor) => anchor.id),
        { width: 150, height: 70 }
      ),
      geometry,
      { minGap: 12 }
    );

    expect(placed).not.toBeNull();
    const a1 = placed?.a1;
    const a2 = placed?.a2;
    const a3 = placed?.a3;
    expect(a1).toBeTruthy();
    expect(a2).toBeTruthy();
    expect(a3).toBeTruthy();
    if (!a1 || !a2 || !a3) {
      return;
    }

    expect(a1.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);
    expect(a2.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);
    expect(a3.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);

    expect(a2.top).toBeGreaterThanOrEqual(a1.top + a1.height + 12);
    expect(a3.top).toBeGreaterThanOrEqual(a2.top + a2.height + 12);
    expect(intersectsImage(a1, geometry)).toBe(false);
    expect(intersectsImage(a2, geometry)).toBe(false);
    expect(intersectsImage(a3, geometry)).toBe(false);
    expect(isInsideCanvas(a1, geometry)).toBe(true);
    expect(isInsideCanvas(a2, geometry)).toBe(true);
    expect(isInsideCanvas(a3, geometry)).toBe(true);
  });
});
