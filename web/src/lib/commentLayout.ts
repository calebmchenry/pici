export interface MarkerAnchor {
  id: string;
  x: number;
  y: number;
}

export interface CardSize {
  width: number;
  height: number;
}

export interface LayoutRect {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface CommentLayoutGeometry {
  canvasBounds: LayoutRect;
  imageRect: LayoutRect;
}

export interface PositionedCard {
  id: string;
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface CommentLayoutOptions {
  minGap?: number;
  defaultCardSize?: CardSize;
}

type LayoutSide = "right" | "left" | "top" | "bottom";

function clamp(value: number, min: number, max: number): number {
  if (value < min) {
    return min;
  }
  if (value > max) {
    return max;
  }
  return value;
}

function normalizeSize(size: CardSize | undefined, fallback: CardSize): CardSize {
  return {
    width: Math.max(1, size?.width ?? fallback.width),
    height: Math.max(1, size?.height ?? fallback.height)
  };
}

function normalizeRect(rect: LayoutRect): LayoutRect {
  return {
    left: rect.left,
    top: rect.top,
    width: Math.max(0, rect.width),
    height: Math.max(0, rect.height)
  };
}

function overlaps(a: PositionedCard, b: PositionedCard, gap: number): boolean {
  const horizontalOverlap = a.left < b.left + b.width + gap && a.left + a.width + gap > b.left;
  const verticalOverlap = a.top < b.top + b.height + gap && a.top + a.height + gap > b.top;
  return horizontalOverlap && verticalOverlap;
}

function intersects(a: PositionedCard, b: LayoutRect): boolean {
  return a.left < b.left + b.width && a.left + a.width > b.left && a.top < b.top + b.height && a.top + a.height > b.top;
}

function overlapsAny(card: PositionedCard, cards: PositionedCard[], gap: number): boolean {
  return cards.some((placed) => overlaps(card, placed, gap));
}

function positionedToMap(cards: PositionedCard[]): Record<string, PositionedCard> {
  const byId: Record<string, PositionedCard> = {};
  for (const card of cards) {
    byId[card.id] = card;
  }
  return byId;
}

function sideBounds(side: LayoutSide, canvas: LayoutRect, imageRect: LayoutRect, gap: number): LayoutRect {
  const canvasRight = canvas.left + canvas.width;
  const canvasBottom = canvas.top + canvas.height;
  const imageRight = imageRect.left + imageRect.width;
  const imageBottom = imageRect.top + imageRect.height;

  if (side === "right") {
    const left = imageRight + gap;
    return normalizeRect({
      left,
      top: canvas.top,
      width: canvasRight - left,
      height: canvas.height
    });
  }

  if (side === "left") {
    return normalizeRect({
      left: canvas.left,
      top: canvas.top,
      width: imageRect.left - gap - canvas.left,
      height: canvas.height
    });
  }

  if (side === "top") {
    return normalizeRect({
      left: canvas.left,
      top: canvas.top,
      width: canvas.width,
      height: imageRect.top - gap - canvas.top
    });
  }

  const top = imageBottom + gap;
  return normalizeRect({
    left: canvas.left,
    top,
    width: canvas.width,
    height: canvasBottom - top
  });
}

function canFitCard(size: CardSize, bounds: LayoutRect): boolean {
  return bounds.width >= size.width && bounds.height >= size.height;
}

function sortByDistance(values: number[], origin: number): number[] {
  const deduped = Array.from(new Set(values.map((value) => Math.round(value * 1000) / 1000)));
  deduped.sort((a, b) => {
    const distanceA = Math.abs(a - origin);
    const distanceB = Math.abs(b - origin);
    if (distanceA !== distanceB) {
      return distanceA - distanceB;
    }
    return a - b;
  });
  return deduped;
}

function buildAxisCandidates(
  start: number,
  min: number,
  max: number,
  size: number,
  placedStarts: Array<{ start: number; end: number }>,
  gap: number,
  preferForward = false
): number[] {
  const values = [start, min, max];
  for (const item of placedStarts) {
    values.push(item.end + gap);
    values.push(item.start - size - gap);
  }

  const inRange = Array.from(
    new Set(
      values
        .filter((value) => value >= min && value <= max)
        .map((value) => Math.round(value * 1000) / 1000)
    )
  );
  if (!preferForward) {
    return sortByDistance(inRange, start);
  }

  const forward = inRange.filter((value) => value >= start).sort((a, b) => a - b);
  const backward = inRange.filter((value) => value < start).sort((a, b) => b - a);
  return [...forward, ...backward];
}

function preferredLeftForSide(
  side: LayoutSide,
  anchor: MarkerAnchor,
  size: CardSize,
  gutter: LayoutRect,
  imageRect: LayoutRect,
  gap: number
): number {
  const maxLeft = gutter.left + gutter.width - size.width;
  if (side === "right") {
    return clamp(imageRect.left + imageRect.width + gap, gutter.left, maxLeft);
  }
  if (side === "left") {
    return clamp(imageRect.left - gap - size.width, gutter.left, maxLeft);
  }
  return clamp(anchor.x - size.width / 2, gutter.left, maxLeft);
}

function preferredTopForSide(
  side: LayoutSide,
  anchor: MarkerAnchor,
  size: CardSize,
  gutter: LayoutRect,
  imageRect: LayoutRect,
  gap: number
): number {
  const maxTop = gutter.top + gutter.height - size.height;
  if (side === "top") {
    return clamp(imageRect.top - gap - size.height, gutter.top, maxTop);
  }
  if (side === "bottom") {
    return clamp(imageRect.top + imageRect.height + gap, gutter.top, maxTop);
  }
  return clamp(anchor.y - size.height / 2, gutter.top, maxTop);
}

function findPlacementInGutter(
  anchor: MarkerAnchor,
  size: CardSize,
  side: LayoutSide,
  gutter: LayoutRect,
  imageRect: LayoutRect,
  placed: PositionedCard[],
  gap: number
): PositionedCard | null {
  const maxLeft = gutter.left + gutter.width - size.width;
  const maxTop = gutter.top + gutter.height - size.height;
  if (maxLeft < gutter.left || maxTop < gutter.top) {
    return null;
  }

  const preferredLeft = preferredLeftForSide(side, anchor, size, gutter, imageRect, gap);
  const preferredTop = preferredTopForSide(side, anchor, size, gutter, imageRect, gap);
  const scanVertical = side === "right" || side === "left";

  const leftCandidates = scanVertical
    ? [preferredLeft]
    : buildAxisCandidates(
        preferredLeft,
        gutter.left,
        maxLeft,
        size.width,
        placed.map((card) => ({ start: card.left, end: card.left + card.width })),
        gap
      );
  const topCandidates = scanVertical
    ? buildAxisCandidates(
        preferredTop,
        gutter.top,
        maxTop,
        size.height,
        placed.map((card) => ({ start: card.top, end: card.top + card.height })),
        gap,
        true
      )
    : [preferredTop];

  for (const top of topCandidates) {
    for (const left of leftCandidates) {
      const candidate: PositionedCard = {
        id: anchor.id,
        left,
        top,
        width: size.width,
        height: size.height
      };

      if (intersects(candidate, imageRect)) {
        continue;
      }
      if (overlapsAny(candidate, placed, gap)) {
        continue;
      }

      return candidate;
    }
  }

  return null;
}

function placeStackedOutsideImage(
  anchor: MarkerAnchor,
  size: CardSize,
  canvas: LayoutRect,
  imageRect: LayoutRect,
  placed: PositionedCard[],
  gap: number
): PositionedCard {
  const left = imageRect.left + imageRect.width + gap;
  let top = canvas.top;
  let candidate: PositionedCard = {
    id: anchor.id,
    left,
    top,
    width: size.width,
    height: size.height
  };

  while (intersects(candidate, imageRect) || overlapsAny(candidate, placed, gap)) {
    top += size.height + gap;
    candidate = { ...candidate, top };
  }

  return candidate;
}

export function layoutCommentCards(
  anchors: MarkerAnchor[],
  measuredSizes: Record<string, CardSize | undefined>,
  geometry: CommentLayoutGeometry,
  options: CommentLayoutOptions = {}
): Record<string, PositionedCard> {
  if (anchors.length === 0) {
    return {};
  }

  const gap = options.minGap ?? 12;
  const fallbackSize = options.defaultCardSize ?? { width: 260, height: 130 };
  const canvasBounds = normalizeRect(geometry.canvasBounds);
  const imageRect = normalizeRect(geometry.imageRect);
  const sides: LayoutSide[] = ["right", "left", "top", "bottom"];

  const placedCards: PositionedCard[] = [];
  const positioned: PositionedCard[] = [];

  for (const anchor of anchors) {
    const size = normalizeSize(measuredSizes[anchor.id], fallbackSize);
    let placement: PositionedCard | null = null;

    for (const side of sides) {
      const gutter = sideBounds(side, canvasBounds, imageRect, gap);
      if (!canFitCard(size, gutter)) {
        continue;
      }

      placement = findPlacementInGutter(anchor, size, side, gutter, imageRect, placedCards, gap);
      if (placement) {
        break;
      }
    }

    if (!placement) {
      placement = placeStackedOutsideImage(anchor, size, canvasBounds, imageRect, placedCards, gap);
    }

    placedCards.push(placement);
    positioned.push(placement);
  }

  return positionedToMap(positioned);
}
