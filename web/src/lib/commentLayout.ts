export interface MarkerAnchor {
  id: string;
  x: number;
  y: number;
}

export interface CardSize {
  width: number;
  height: number;
}

export interface LayoutBounds {
  width: number;
  height: number;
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

function overlaps(a: PositionedCard, b: PositionedCard, gap: number): boolean {
  const horizontalOverlap = a.left < b.left + b.width + gap && a.left + a.width + gap > b.left;
  const verticalOverlap = a.top < b.top + b.height + gap && a.top + a.height + gap > b.top;
  return horizontalOverlap && verticalOverlap;
}

function positionedToMap(cards: PositionedCard[]): Record<string, PositionedCard> {
  const byId: Record<string, PositionedCard> = {};
  for (const card of cards) {
    byId[card.id] = card;
  }
  return byId;
}

export function layoutCommentCards(
  anchors: MarkerAnchor[],
  measuredSizes: Record<string, CardSize | undefined>,
  bounds: LayoutBounds,
  options: CommentLayoutOptions = {}
): Record<string, PositionedCard> {
  if (anchors.length === 0) {
    return {};
  }

  const gap = options.minGap ?? 12;
  const fallbackSize = options.defaultCardSize ?? { width: 260, height: 130 };

  const cards: Array<PositionedCard & { targetTop: number; index: number }> = anchors.map(
    (anchor, index) => {
      const size = normalizeSize(measuredSizes[anchor.id], fallbackSize);
      const maxLeft = Math.max(0, bounds.width - size.width);
      const maxTop = Math.max(0, bounds.height - size.height);

      let left = anchor.x + gap;
      if (left + size.width > bounds.width) {
        left = anchor.x - gap - size.width;
      }

      let top = anchor.y + gap;
      if (top + size.height > bounds.height) {
        top = anchor.y - gap - size.height;
      }

      left = clamp(left, 0, maxLeft);
      top = clamp(top, 0, maxTop);

      return {
        id: anchor.id,
        left,
        top,
        width: size.width,
        height: size.height,
        targetTop: top,
        index
      };
    }
  );

  const byTargetY = [...cards].sort((a, b) => {
    if (a.targetTop !== b.targetTop) {
      return a.targetTop - b.targetTop;
    }
    return a.index - b.index;
  });

  const placed: PositionedCard[] = [];
  for (const card of byTargetY) {
    let nextTop = card.top;
    for (const prev of placed) {
      if (overlaps({ ...card, top: nextTop }, prev, gap)) {
        nextTop = prev.top + prev.height + gap;
      }
    }

    const maxTop = Math.max(0, bounds.height - card.height);
    card.top = clamp(nextTop, 0, maxTop);
    placed.push(card);
  }

  const placedById = positionedToMap(placed);
  const restoredOrder = cards.map((card) => placedById[card.id]);
  return positionedToMap(restoredOrder);
}
