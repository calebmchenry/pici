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

describe("layoutCommentCards", () => {
  it("positions cards outside the image rect", () => {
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

    for (const anchor of anchors) {
      expect(intersectsImage(placed[anchor.id], geometry)).toBe(false);
    }
  });

  it("uses fallback order right -> left -> top -> bottom -> stacked", () => {
    const cardSize = { width: 42, height: 18 };

    const useLeft: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 260, height: 220 },
      imageRect: { left: 100, top: 40, width: 140, height: 140 }
    };
    const leftPlacement = layoutCommentCards(
      [{ id: "a1", x: 160, y: 110 }],
      { a1: cardSize },
      useLeft,
      { minGap: 10 }
    ).a1;
    expect(leftPlacement.left + leftPlacement.width).toBeLessThanOrEqual(useLeft.imageRect.left - 10);

    const useTop: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 240, height: 220 },
      imageRect: { left: 10, top: 110, width: 220, height: 90 }
    };
    const topPlacement = layoutCommentCards(
      [{ id: "a1", x: 110, y: 155 }],
      { a1: cardSize },
      useTop,
      { minGap: 10 }
    ).a1;
    expect(topPlacement.top + topPlacement.height).toBeLessThanOrEqual(useTop.imageRect.top - 10);

    const useBottom: CommentLayoutGeometry = {
      canvasBounds: { left: 0, top: 0, width: 240, height: 220 },
      imageRect: { left: 10, top: 10, width: 220, height: 180 }
    };
    const bottomPlacement = layoutCommentCards(
      [{ id: "a1", x: 110, y: 100 }],
      { a1: cardSize },
      useBottom,
      { minGap: 10 }
    ).a1;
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
    ).a1;
    expect(stackedPlacement.left).toBeGreaterThanOrEqual(230);
    expect(intersectsImage(stackedPlacement, stackedGeometry)).toBe(false);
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

    expect(placed.a1.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);
    expect(placed.a2.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);
    expect(placed.a3.left).toBeGreaterThanOrEqual(geometry.imageRect.left + geometry.imageRect.width + 12);

    expect(placed.a2.top).toBeGreaterThanOrEqual(placed.a1.top + placed.a1.height + 12);
    expect(placed.a3.top).toBeGreaterThanOrEqual(placed.a2.top + placed.a2.height + 12);
  });
});
