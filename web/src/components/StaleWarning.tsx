interface StaleWarningProps {
  storedWidth: number;
  storedHeight: number;
  width: number;
  height: number;
  onDismiss: () => void;
}

export function StaleWarning(props: StaleWarningProps) {
  return (
    <div className="stale-warning" role="status">
      <p>
        Image dimensions changed from {props.storedWidth}x{props.storedHeight} to {props.width}x
        {props.height}. Marker placement may look different.
      </p>
      <button type="button" onClick={props.onDismiss}>
        Dismiss
      </button>
    </div>
  );
}
