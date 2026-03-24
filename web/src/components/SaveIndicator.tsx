import type { SaveStatus } from "../types";

interface SaveIndicatorProps {
  status: SaveStatus;
}

export function SaveIndicator(props: SaveIndicatorProps) {
  let label = "Saved";
  if (props.status === "saving") {
    label = "Saving...";
  } else if (props.status === "error") {
    label = "Error saving";
  }

  return <p className={`save-indicator save-${props.status}`}>{label}</p>;
}
