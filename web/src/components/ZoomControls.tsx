interface ZoomControlsProps {
  scale: number;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onResetZoom: () => void;
}

export function ZoomControls(props: ZoomControlsProps) {
  const percentage = Math.round(props.scale * 100);

  return (
    <div className="zoom-controls" role="group" aria-label="Zoom controls">
      <button
        type="button"
        className="zoom-control-button"
        aria-label="Zoom out"
        onClick={props.onZoomOut}
      >
        -
      </button>
      <button
        type="button"
        className="zoom-control-button"
        aria-label="Reset zoom"
        onClick={props.onResetZoom}
      >
        {percentage}%
      </button>
      <button
        type="button"
        className="zoom-control-button"
        aria-label="Zoom in"
        onClick={props.onZoomIn}
      >
        +
      </button>
    </div>
  );
}
