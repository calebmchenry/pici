import { useEffect, useMemo, useState } from "preact/hooks";
import { getAnnotations, getMeta } from "./lib/api";
import { useAutoSave } from "./hooks/useAutoSave";
import { ImageCanvas } from "./components/ImageCanvas";
import { CommentPanel } from "./components/CommentPanel";
import { SaveIndicator } from "./components/SaveIndicator";
import { StaleWarning } from "./components/StaleWarning";
import type { Annotation, Meta } from "./types";

export function App() {
  const [meta, setMeta] = useState<Meta | null>(null);
  const [annotations, setAnnotations] = useState<Annotation[]>([]);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [imageUnavailable, setImageUnavailable] = useState(false);
  const [didLoadInitialData, setDidLoadInitialData] = useState(false);
  const [newestAnnotationId, setNewestAnnotationId] = useState<string | null>(null);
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

  const showStaleWarning = useMemo(() => {
    if (!meta || staleDismissed) {
      return false;
    }
    if (meta.storedWidth <= 0 || meta.storedHeight <= 0) {
      return false;
    }
    return meta.storedWidth !== meta.width || meta.storedHeight !== meta.height;
  }, [meta, staleDismissed]);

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

    setAnnotations((current) => [...current, annotation]);
    setNewestAnnotationId(annotation.id);
  };

  const handleCommentChange = (id: string, comment: string) => {
    if (!canEdit) {
      return;
    }

    setAnnotations((current) =>
      current.map((annotation) => (annotation.id === id ? { ...annotation, comment } : annotation))
    );
  };

  const handleDelete = (id: string) => {
    if (!canEdit) {
      return;
    }

    setAnnotations((current) => current.filter((annotation) => annotation.id !== id));
  };

  return (
    <main className="app-shell">
      <header className="top-bar">
        <div>
          <h1>Pici Annotate</h1>
          <p>{meta?.image ?? "Loading image..."}</p>
        </div>
        <SaveIndicator status={saveStatus} />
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

      <section className="workspace">
        {meta ? (
          <ImageCanvas
            annotations={annotations}
            naturalWidth={meta.width}
            naturalHeight={meta.height}
            newestAnnotationId={newestAnnotationId}
            onAddAnnotation={handleAddAnnotation}
            onImageError={() => setImageUnavailable(true)}
          />
        ) : (
          <section className="canvas-placeholder">
            <p>Loading image...</p>
          </section>
        )}
        <CommentPanel
          annotations={annotations}
          disabled={!canEdit}
          onCommentChange={handleCommentChange}
          onDelete={handleDelete}
        />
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
