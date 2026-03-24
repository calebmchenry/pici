import { useEffect, useMemo, useRef } from "preact/hooks";
import type { ComponentChildren, CSSProperties } from "preact";
import { screenToImage } from "../lib/coordinates";
import { useZoomPan, type ZoomPanActions } from "../hooks/useZoomPan";
import { ZoomControls } from "./ZoomControls";
import type { Annotation } from "../types";

export interface ImageCanvasZoomActions extends ZoomPanActions {}

interface ImageCanvasProps {
  imageSrc: string;
  annotations: Annotation[];
  naturalWidth: number;
  naturalHeight: number;
  newestAnnotationId: string | null;
  selectedId: string | null;
  hoveredId: string | null;
  commentsVisible: boolean;
  isStackedLayout: boolean;
  emptyStateVisible: boolean;
  cards: ComponentChildren;
  onAddAnnotation: (x: number, y: number) => void;
  onSelectAnnotation: (id: string) => void;
  onHoverAnnotation: (id: string | null) => void;
  onMarkerAnimationEnd: (id: string) => void;
  onImageBoundsChange: (width: number, height: number) => void;
  onImageError: () => void;
  onZoomActionsChange?: (actions: ImageCanvasZoomActions | null) => void;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function ImageCanvas(props: ImageCanvasProps) {
  const imageRef = useRef<HTMLImageElement>(null);
  const viewportRef = useRef<HTMLDivElement>(null);
  const frameRef = useRef<number | null>(null);

  const zoomEnabled = !props.isStackedLayout && props.naturalWidth > 0 && props.naturalHeight > 0;
  const zoomPan = useZoomPan({
    enabled: zoomEnabled,
    viewportRef
  });

  useEffect(() => {
    if (!props.onZoomActionsChange) {
      return;
    }

    if (!zoomEnabled) {
      props.onZoomActionsChange(null);
      return;
    }

    props.onZoomActionsChange({
      zoomIn: zoomPan.zoomIn,
      zoomOut: zoomPan.zoomOut,
      resetZoom: zoomPan.resetZoom
    });

    return () => {
      props.onZoomActionsChange?.(null);
    };
  }, [props.onZoomActionsChange, zoomEnabled, zoomPan.resetZoom, zoomPan.zoomIn, zoomPan.zoomOut]);

  const emitImageBounds = () => {
    const image = imageRef.current;
    if (!image) {
      return;
    }

    props.onImageBoundsChange(image.offsetWidth, image.offsetHeight);
  };

  const scheduleBoundsUpdate = () => {
    if (frameRef.current !== null) {
      return;
    }
    frameRef.current = window.requestAnimationFrame(() => {
      frameRef.current = null;
      emitImageBounds();
    });
  };

  useEffect(() => {
    emitImageBounds();

    const image = imageRef.current;
    if (!image) {
      return;
    }

    if (typeof ResizeObserver === "undefined") {
      const handleResize = () => emitImageBounds();
      window.addEventListener("resize", handleResize);
      return () => {
        window.removeEventListener("resize", handleResize);
      };
    }

    const observer = new ResizeObserver(() => {
      scheduleBoundsUpdate();
    });
    observer.observe(image);

    return () => {
      observer.disconnect();
    };
  }, [props.naturalWidth, props.naturalHeight]);

  useEffect(() => {
    return () => {
      if (frameRef.current !== null) {
        window.cancelAnimationFrame(frameRef.current);
      }
    };
  }, []);

  const handleImageClick = (event: MouseEvent) => {
    if (zoomPan.isPanning || zoomPan.isSpaceHeld || zoomPan.consumeClickSuppression()) {
      return;
    }

    const image = imageRef.current;
    const viewport = viewportRef.current;
    if (!image || !viewport) {
      return;
    }

    const point = screenToImage(
      event.clientX,
      event.clientY,
      viewport.getBoundingClientRect(),
      zoomPan.scale,
      zoomPan.panX,
      zoomPan.panY,
      props.naturalWidth,
      props.naturalHeight,
      image.offsetWidth,
      image.offsetHeight
    );
    props.onAddAnnotation(point.x, point.y);
  };

  const stageStyle = useMemo(
    () =>
      ({
        transform: `translate(${zoomPan.panX}px, ${zoomPan.panY}px) scale(${zoomPan.scale})`,
        "--zoom-scale": `${zoomPan.scale}`
      }) as CSSProperties,
    [zoomPan.panX, zoomPan.panY, zoomPan.scale]
  );

  return (
    <section className="image-canvas">
      <div className="image-wrap">
        <div
          ref={viewportRef}
          className={classNames(
            "zoom-viewport",
            zoomPan.cursorMode === "crosshair" && "zoom-cursor-crosshair",
            zoomPan.cursorMode === "grab" && "zoom-cursor-grab",
            zoomPan.cursorMode === "grabbing" && "zoom-cursor-grabbing"
          )}
          onWheel={zoomPan.handleWheel}
          onPointerDown={zoomPan.handlePointerDown}
          onPointerMove={zoomPan.handlePointerMove}
          onPointerUp={zoomPan.handlePointerUp}
          onPointerCancel={zoomPan.handlePointerCancel}
        >
          <div
            className={classNames(
              "image-stage",
              zoomPan.transitionEnabled && "image-stage-transition"
            )}
            style={stageStyle}
          >
            <img
              ref={imageRef}
              className="target-image"
              src={props.imageSrc}
              alt="Target annotation"
              onClick={handleImageClick}
              onLoad={emitImageBounds}
              onError={props.onImageError}
            />
            <ol className="marker-layer">
              {props.annotations.map((annotation, index) => {
                const markerStyle = {
                  left: `${(annotation.x / props.naturalWidth) * 100}%`,
                  top: `${(annotation.y / props.naturalHeight) * 100}%`,
                  "--marker-counter-scale": `${1 / zoomPan.scale}`
                } as CSSProperties;
                const markerClassName = classNames(
                  "marker",
                  annotation.id !== props.newestAnnotationId && "marker-enter",
                  annotation.id === props.newestAnnotationId && "marker-new",
                  annotation.id === props.selectedId && "marker-selected",
                  annotation.id === props.hoveredId && "marker-hovered"
                );

                return (
                  <li key={annotation.id}>
                    <button
                      type="button"
                      className={markerClassName}
                      style={markerStyle}
                      aria-label={`Annotation ${index + 1}`}
                      onClick={(event) => {
                        event.stopPropagation();
                        props.onSelectAnnotation(annotation.id);
                      }}
                      onAnimationEnd={() => {
                        if (annotation.id === props.newestAnnotationId) {
                          props.onMarkerAnimationEnd(annotation.id);
                        }
                      }}
                      onMouseEnter={() => props.onHoverAnnotation(annotation.id)}
                      onMouseLeave={() => props.onHoverAnnotation(null)}
                    >
                      {index + 1}
                    </button>
                  </li>
                );
              })}
            </ol>
            <div
              className={classNames(
                "floating-card-layer",
                !props.commentsVisible && "floating-card-layer-hidden",
                props.isStackedLayout && "floating-card-layer-stacked"
              )}
            >
              {props.cards}
            </div>
          </div>

          {props.emptyStateVisible ? (
            <p className="canvas-empty-state">Click anywhere on the image to place your first marker.</p>
          ) : null}

          {zoomEnabled ? (
            <ZoomControls
              scale={zoomPan.scale}
              onZoomIn={zoomPan.zoomIn}
              onZoomOut={zoomPan.zoomOut}
              onResetZoom={zoomPan.resetZoom}
            />
          ) : null}
        </div>
      </div>
    </section>
  );
}
