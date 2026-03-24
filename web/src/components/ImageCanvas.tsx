import { clickToImageCoords } from "../lib/coordinates";
import type { Annotation } from "../types";

interface ImageCanvasProps {
  annotations: Annotation[];
  naturalWidth: number;
  naturalHeight: number;
  newestAnnotationId: string | null;
  selectedId: string | null;
  hoveredId: string | null;
  onAddAnnotation: (x: number, y: number) => void;
  onSelectAnnotation: (id: string) => void;
  onHoverAnnotation: (id: string | null) => void;
  onImageError: () => void;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function ImageCanvas(props: ImageCanvasProps) {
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
        <img
          className="target-image"
          src="/api/image"
          alt="Target annotation"
          onClick={handleImageClick}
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
                  onMouseEnter={() => props.onHoverAnnotation(annotation.id)}
                  onMouseLeave={() => props.onHoverAnnotation(null)}
                >
                  {index + 1}
                </button>
              </li>
            );
          })}
        </ol>
      </div>
    </section>
  );
}
