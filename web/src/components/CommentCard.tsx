import { useEffect, useRef } from "preact/hooks";
import type { Annotation } from "../types";

interface CommentCardProps {
  annotation: Annotation;
  index: number;
  disabled?: boolean;
  isSelected: boolean;
  isHovered: boolean;
  onCommentChange: (id: string, comment: string) => void;
  onDelete: (id: string) => void;
  onSelect: (id: string) => void;
  onMouseEnter: () => void;
  onMouseLeave: () => void;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function CommentCard(props: CommentCardProps) {
  const cardRef = useRef<HTMLElement>(null);
  const lastSelectedRef = useRef(false);

  useEffect(() => {
    if (props.isSelected && !lastSelectedRef.current) {
      cardRef.current?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }
    lastSelectedRef.current = props.isSelected;
  }, [props.isSelected]);

  const handleCardClick = (event: MouseEvent) => {
    const target = event.target as Element | null;
    if (target?.closest("button,textarea")) {
      return;
    }
    props.onSelect(props.annotation.id);
  };

  return (
    <article
      ref={cardRef}
      className={classNames(
        "comment-card",
        props.isSelected && "comment-card-selected",
        props.isHovered && "comment-card-hovered"
      )}
      onClick={handleCardClick}
      onMouseEnter={props.onMouseEnter}
      onMouseLeave={props.onMouseLeave}
    >
      <header className="comment-card-header">
        <span className="comment-number">{props.index + 1}</span>
        <button
          type="button"
          className="comment-delete"
          aria-label="Delete annotation"
          disabled={props.disabled}
          onClick={(event) => {
            event.stopPropagation();
            props.onDelete(props.annotation.id);
          }}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
              fill="currentColor"
              d="M9 3h6l1 2h4v2H4V5h4l1-2Zm-2 6h2v9H7V9Zm4 0h2v9h-2V9Zm4 0h2v9h-2V9Z"
            />
          </svg>
        </button>
      </header>
      <textarea
        className="comment-input"
        value={props.annotation.comment}
        placeholder="Add a comment"
        rows={3}
        disabled={props.disabled}
        onClick={(event) => {
          event.stopPropagation();
        }}
        onInput={(event) => {
          const target = event.currentTarget as HTMLTextAreaElement;
          props.onCommentChange(props.annotation.id, target.value);
        }}
      />
    </article>
  );
}
