import { useEffect, useRef } from "preact/hooks";
import type { ComponentChildren } from "preact";
import { clickToImageCoords } from "../lib/coordinates";
import type { Annotation } from "../types";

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
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function ImageCanvas(props: ImageCanvasProps) {
  const imageRef = useRef<HTMLImageElement>(null);
  const frameRef = useRef<number | null>(null);

  const emitImageBounds = () => {
    const image = imageRef.current;
    if (!image) {
      return;
    }
    const rect = image.getBoundingClientRect();
    props.onImageBoundsChange(rect.width, rect.height);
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
    const image = event.currentTarget as HTMLImageElement;
    const rect = image.getBoundingClientRect();

    const point = clickToImageCoords(
      event.clientX,
      event.clientY,
      rect,
      props.naturalWidth,
      props.naturalHeight
    );
    props.onAddAnnotation(point.x, point.y);
  };

  return (
    <section className="image-canvas">
      <div className="image-wrap">
        <div className="image-stage">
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
                top: `${(annotation.y / props.naturalHeight) * 100}%`
              };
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
          {props.emptyStateVisible ? (
            <p className="canvas-empty-state">Click anywhere on the image to place your first marker.</p>
          ) : null}
        </div>
      </div>
    </section>
  );
}
