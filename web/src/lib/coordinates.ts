export interface RectLike {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface Point {
  x: number;
  y: number;
}

export function clickToImageCoords(
  clickX: number,
  clickY: number,
  renderedRect: RectLike,
  naturalWidth: number,
  naturalHeight: number
): Point {
  if (renderedRect.width <= 0 || renderedRect.height <= 0) {
    return { x: 0, y: 0 };
  }

  return {
    x: Math.round(((clickX - renderedRect.left) / renderedRect.width) * naturalWidth),
    y: Math.round(((clickY - renderedRect.top) / renderedRect.height) * naturalHeight)
  };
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

export function screenToImage(
  clientX: number,
  clientY: number,
  viewportRect: RectLike,
  scale: number,
  panX: number,
  panY: number,
  naturalWidth: number,
  naturalHeight: number,
  renderedWidth: number,
  renderedHeight: number
): Point {
  if (
    naturalWidth <= 0 ||
    naturalHeight <= 0 ||
    renderedWidth <= 0 ||
    renderedHeight <= 0 ||
    scale === 0
  ) {
    return { x: 0, y: 0 };
  }

  const stageX = (clientX - viewportRect.left - panX) / scale;
  const stageY = (clientY - viewportRect.top - panY) / scale;
  const imageX = stageX * (naturalWidth / renderedWidth);
  const imageY = stageY * (naturalHeight / renderedHeight);

  return {
    x: clamp(Math.round(imageX), 0, Math.max(0, naturalWidth - 1)),
    y: clamp(Math.round(imageY), 0, Math.max(0, naturalHeight - 1))
  };
}

export function nudge(
  x: number,
  y: number,
  dx: number,
  dy: number,
  width: number,
  height: number
): Point {
  const maxX = Math.max(0, width - 1);
  const maxY = Math.max(0, height - 1);
  return {
    x: Math.max(0, Math.min(maxX, x + dx)),
    y: Math.max(0, Math.min(maxY, y + dy))
  };
}
