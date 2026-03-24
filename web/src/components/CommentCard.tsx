import type { Annotation } from "../types";

interface CommentCardProps {
  annotation: Annotation;
  index: number;
  disabled?: boolean;
  onCommentChange: (id: string, comment: string) => void;
  onDelete: (id: string) => void;
}

export function CommentCard(props: CommentCardProps) {
  return (
    <article className="comment-card">
      <header className="comment-card-header">
        <span className="comment-number">{props.index + 1}</span>
        <button
          type="button"
          className="comment-delete"
          disabled={props.disabled}
          onClick={() => props.onDelete(props.annotation.id)}
        >
          Delete
        </button>
      </header>
      <textarea
        className="comment-input"
        value={props.annotation.comment}
        placeholder="Add a comment"
        rows={3}
        disabled={props.disabled}
        onInput={(event) => {
          const target = event.currentTarget as HTMLTextAreaElement;
          props.onCommentChange(props.annotation.id, target.value);
        }}
      />
    </article>
  );
}
