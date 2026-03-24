import { CommentCard } from "./CommentCard";
import type { Annotation } from "../types";

interface CommentPanelProps {
  annotations: Annotation[];
  disabled?: boolean;
  onCommentChange: (id: string, comment: string) => void;
  onDelete: (id: string) => void;
}

export function CommentPanel(props: CommentPanelProps) {
  return (
    <aside className="comment-panel">
      <div className="comment-panel-header">
        <h2>Annotations</h2>
        <span>{props.annotations.length}</span>
      </div>
      {props.annotations.length === 0 ? (
        <p className="empty-state">Click the image to place your first marker.</p>
      ) : (
        <div className="comment-list">
          {props.annotations.map((annotation, index) => (
            <CommentCard
              key={annotation.id}
              annotation={annotation}
              index={index}
              disabled={props.disabled}
              onCommentChange={props.onCommentChange}
              onDelete={props.onDelete}
            />
          ))}
        </div>
      )}
    </aside>
  );
}
