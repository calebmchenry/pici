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
