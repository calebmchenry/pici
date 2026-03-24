import { clickToImageCoords } from "../lib/coordinates";
import type { Annotation } from "../types";

interface ImageCanvasProps {
  annotations: Annotation[];
  naturalWidth: number;
  naturalHeight: number;
  newestAnnotationId: string | null;
  onAddAnnotation: (x: number, y: number) => void;
  onImageError: () => void;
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
        <ol className="marker-layer" aria-hidden="true">
          {props.annotations.map((annotation, index) => {
            const markerStyle = {
              left: `${(annotation.x / props.naturalWidth) * 100}%`,
              top: `${(annotation.y / props.naturalHeight) * 100}%`
            };
            const markerClassName =
              annotation.id === props.newestAnnotationId ? "marker marker-new" : "marker";

            return (
              <li key={annotation.id} className={markerClassName} style={markerStyle}>
                {index + 1}
              </li>
            );
          })}
        </ol>
      </div>
    </section>
  );
}
