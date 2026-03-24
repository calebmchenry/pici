import { useEffect, useMemo, useState } from "preact/hooks";
import { getAnnotations, getMeta } from "./lib/api";
import { useAutoSave } from "./hooks/useAutoSave";
import { ImageCanvas } from "./components/ImageCanvas";
import { CommentPanel } from "./components/CommentPanel";
import { SaveIndicator } from "./components/SaveIndicator";
import { StaleWarning } from "./components/StaleWarning";
import { nudge } from "./lib/coordinates";
import type { Annotation, Meta } from "./types";

function isEditableElement(element: Element | null): boolean {
  if (element instanceof HTMLTextAreaElement) {
    return true;
  }
  if (element instanceof HTMLInputElement) {
    return true;
  }
  if (element instanceof HTMLSelectElement) {
    return true;
  }
  if (element instanceof HTMLElement && element.isContentEditable) {
    return true;
  }
  return false;
}

function classNames(...values: Array<string | false>): string {
  return values.filter(Boolean).join(" ");
}

export function App() {
  const [meta, setMeta] = useState<Meta | null>(null);
  const [annotations, setAnnotations] = useState<Annotation[]>([]);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [imageUnavailable, setImageUnavailable] = useState(false);
  const [didLoadInitialData, setDidLoadInitialData] = useState(false);
  const [newestAnnotationId, setNewestAnnotationId] = useState<string | null>(null);
  const [selectedAnnotationId, setSelectedAnnotationId] = useState<string | null>(null);
  const [hoveredAnnotationId, setHoveredAnnotationId] = useState<string | null>(null);
  const [commentsVisible, setCommentsVisible] = useState(true);
  const [pendingPlacementId, setPendingPlacementId] = useState<string | null>(null);
  const [staleDismissed, setStaleDismissed] = useState(false);

  useEffect(() => {
    let canceled = false;

    const load = async () => {
      try {
        const [metaResponse, annotationsResponse] = await Promise.all([getMeta(), getAnnotations()]);
        if (canceled) {
          return;
        }

        setMeta(metaResponse);
        setAnnotations(annotationsResponse.annotations);
        setLoadError(null);
      } catch (error) {
        if (canceled) {
          return;
        }

        const message = error instanceof Error ? error.message : "Failed to load annotation data";
        setLoadError(message);
      } finally {
        if (!canceled) {
          setDidLoadInitialData(true);
        }
      }
    };

    load();
    return () => {
      canceled = true;
    };
  }, []);

  const canEdit = didLoadInitialData && loadError === null && !imageUnavailable;
  const saveStatus = useAutoSave(annotations, { enabled: canEdit });

  const showStaleWarning = useMemo(() => {
    if (!meta || staleDismissed) {
      return false;
    }
    if (meta.storedWidth <= 0 || meta.storedHeight <= 0) {
      return false;
    }
    return meta.storedWidth !== meta.width || meta.storedHeight !== meta.height;
  }, [meta, staleDismissed]);

  const handleDelete = (id: string) => {
    if (!canEdit) {
      return;
    }

    setAnnotations((current) => current.filter((annotation) => annotation.id !== id));
    setSelectedAnnotationId((current) => (current === id ? null : current));
    setHoveredAnnotationId((current) => (current === id ? null : current));
    setPendingPlacementId((current) => (current === id ? null : current));
    setNewestAnnotationId((current) => (current === id ? null : current));
  };

  const handleAddAnnotation = (x: number, y: number) => {
    if (!canEdit) {
      return;
    }

    const annotation: Annotation = {
      id: crypto.randomUUID(),
      x,
      y,
      comment: ""
    };

    setAnnotations((current) => {
      let next = current;
      if (pendingPlacementId) {
        const pending = current.find((item) => item.id === pendingPlacementId);
        if (pending && pending.comment.trim().length === 0) {
          next = current.filter((item) => item.id !== pendingPlacementId);
        }
      }

      return [...next, annotation];
    });

    setNewestAnnotationId(annotation.id);
    setSelectedAnnotationId(annotation.id);
    setHoveredAnnotationId(null);
    setPendingPlacementId(annotation.id);
  };

  const handleCommentChange = (id: string, comment: string) => {
    if (!canEdit) {
      return;
    }

    setAnnotations((current) =>
      current.map((annotation) => (annotation.id === id ? { ...annotation, comment } : annotation))
    );
    setPendingPlacementId((current) => (current === id ? null : current));
  };

  useEffect(() => {
    if (!newestAnnotationId) {
      return;
    }

    const timeout = window.setTimeout(() => {
      setNewestAnnotationId((current) => (current === newestAnnotationId ? null : current));
    }, 350);

    return () => {
      window.clearTimeout(timeout);
    };
  }, [newestAnnotationId]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        if (pendingPlacementId) {
          handleDelete(pendingPlacementId);
        } else {
          setSelectedAnnotationId(null);
        }
        return;
      }

      if (isEditableElement(document.activeElement)) {
        return;
      }

      if (!selectedAnnotationId) {
        return;
      }

      if (event.key === "Delete" || event.key === "Backspace") {
        event.preventDefault();
        handleDelete(selectedAnnotationId);
        return;
      }

      if (!meta || !canEdit) {
        return;
      }

      const dx = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
      const dy = event.key === "ArrowUp" ? -1 : event.key === "ArrowDown" ? 1 : 0;
      if (dx === 0 && dy === 0) {
        return;
      }

      event.preventDefault();
      setAnnotations((current) =>
        current.map((annotation) => {
          if (annotation.id !== selectedAnnotationId) {
            return annotation;
          }

          const point = nudge(annotation.x, annotation.y, dx, dy, meta.width, meta.height);
          return {
            ...annotation,
            ...point
          };
        })
      );
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [canEdit, handleDelete, meta, pendingPlacementId, selectedAnnotationId]);

  useEffect(() => {
    if (!commentsVisible) {
      setHoveredAnnotationId(null);
    }
  }, [commentsVisible]);

  return (
    <main className="app-shell">
      <header className="top-bar">
        <div>
          <h1>Pici Annotate</h1>
          <p>{meta?.image ?? "Loading image..."}</p>
        </div>
        <div className="top-bar-actions">
          <button
            type="button"
            className="visibility-toggle"
            aria-label={commentsVisible ? "Hide comments" : "Show comments"}
            aria-pressed={commentsVisible}
            onClick={() => setCommentsVisible((value) => !value)}
          >
            {commentsVisible ? (
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M2.7 4.1 1.3 5.5l4 4A13.2 13.2 0 0 0 0 12c2.3 4.2 6.8 7 12 7 1.9 0 3.7-.4 5.3-1l4 4 1.4-1.4L2.7 4.1Zm10.7 10.7-2-2a2.5 2.5 0 0 0 2 2Zm4-1.2 1.5 1.5A14 14 0 0 0 24 12c-2.3-4.2-6.8-7-12-7-1.3 0-2.6.2-3.8.6l1.6 1.6A8.4 8.4 0 0 1 12 7c2.8 0 5 2.2 5 5 0 .6-.1 1.1-.3 1.6Z"
                />
              </svg>
            ) : (
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M12 5c-5.2 0-9.7 2.8-12 7 2.3 4.2 6.8 7 12 7s9.7-2.8 12-7c-2.3-4.2-6.8-7-12-7Zm0 12a5 5 0 1 1 0-10 5 5 0 0 1 0 10Zm0-2.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z"
                />
              </svg>
            )}
          </button>
          <SaveIndicator status={saveStatus} />
        </div>
      </header>

      {loadError ? (
        <section className="error-panel" role="alert">
          <h2>Unable to load annotations</h2>
          <p>{loadError}</p>
        </section>
      ) : null}

      {showStaleWarning && meta ? (
        <StaleWarning
          storedWidth={meta.storedWidth}
          storedHeight={meta.storedHeight}
          width={meta.width}
          height={meta.height}
          onDismiss={() => setStaleDismissed(true)}
        />
      ) : null}

      <section className={classNames("workspace", !commentsVisible && "workspace--comments-hidden")}>
        {meta ? (
          <ImageCanvas
            annotations={annotations}
            naturalWidth={meta.width}
            naturalHeight={meta.height}
            newestAnnotationId={newestAnnotationId}
            selectedId={selectedAnnotationId}
            hoveredId={hoveredAnnotationId}
            onAddAnnotation={handleAddAnnotation}
            onSelectAnnotation={setSelectedAnnotationId}
            onHoverAnnotation={setHoveredAnnotationId}
            onImageError={() => setImageUnavailable(true)}
          />
        ) : (
          <section className="canvas-placeholder">
            <p>Loading image...</p>
          </section>
        )}
        {commentsVisible ? (
          <CommentPanel
            annotations={annotations}
            disabled={!canEdit}
            selectedAnnotationId={selectedAnnotationId}
            hoveredAnnotationId={hoveredAnnotationId}
            onCommentChange={handleCommentChange}
            onDelete={handleDelete}
            onSelectAnnotation={setSelectedAnnotationId}
            onHoverAnnotation={setHoveredAnnotationId}
          />
        ) : null}
      </section>

      {imageUnavailable ? (
        <section className="error-panel" role="alert">
          <h2>Image unavailable</h2>
          <p>The source image could not be loaded. Editing is disabled.</p>
        </section>
      ) : null}
    </main>
  );
}
