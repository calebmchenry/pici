import type { SaveStatus } from "../types";

interface SaveIndicatorProps {
  status: SaveStatus;
  errorMessage?: string | null;
  onRetry?: () => void;
}

export function SaveIndicator(props: SaveIndicatorProps) {
  let label = "Saved";
  if (props.status === "saving") {
    label = "Saving...";
  } else if (props.status === "error") {
    label = "Save failed";
  }

  return (
    <div className={`save-indicator save-${props.status}`} role="status" aria-live="polite">
      <span className="save-indicator-label">{label}</span>
      {props.status === "error" ? (
        <span className="save-indicator-detail">{props.errorMessage ?? "Please retry."}</span>
      ) : null}
      {props.status === "error" && props.onRetry ? (
        <button type="button" className="save-indicator-retry" onClick={props.onRetry}>
          Retry
        </button>
      ) : null}
    </div>
  );
}
