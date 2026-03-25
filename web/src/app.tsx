import { useCallback, useEffect, useMemo, useRef, useState } from "preact/hooks";
import {
  ImageCanvas,
  type CanvasGeometry,
  type ImageCanvasZoomActions
} from "./components/ImageCanvas";
import { CommentCard } from "./components/CommentCard";
import { DirectorySidebar } from "./components/DirectorySidebar";
import { SaveIndicator } from "./components/SaveIndicator";
import { StaleWarning } from "./components/StaleWarning";
import { useAutoSave } from "./hooks/useAutoSave";
import { useUndoRedo } from "./hooks/useUndoRedo";
import { nudge } from "./lib/coordinates";
import { generateShortId } from "./lib/ids";
import { isEditableElement } from "./lib/isEditableElement";
import { layoutCommentCards, type CardSize, type PositionedCard } from "./lib/commentLayout";
import { getAnnotations, getMeta, getSession } from "./lib/api";
import type { Annotation, Meta, SessionInfo } from "./types";

const COMMENT_HISTORY_DEBOUNCE_MS = 500;
const EMPTY_GEOMETRY: CanvasGeometry = {
  canvasBounds: { left: 0, top: 0, width: 0, height: 0 },
  imageRect: { left: 0, top: 0, width: 0, height: 0 }
};

interface ExitingCard {
  annotation: Annotation;
  index: number;
}

interface DeleteOptions {
  animateExit?: boolean;
}

function withoutKey<T>(record: Record<string, T>, key: string): Record<string, T> {
  if (!(key in record)) {
    return record;
  }
  const next = { ...record };
  delete next[key];
  return next;
}

function readStackedLayout(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return false;
  }
  return window.matchMedia("(max-width: 960px)").matches;
}

function sameGeometry(a: CanvasGeometry, b: CanvasGeometry): boolean {
  return (
    a.canvasBounds.left === b.canvasBounds.left &&
    a.canvasBounds.top === b.canvasBounds.top &&
    a.canvasBounds.width === b.canvasBounds.width &&
    a.canvasBounds.height === b.canvasBounds.height &&
    a.imageRect.left === b.imageRect.left &&
    a.imageRect.top === b.imageRect.top &&
    a.imageRect.width === b.imageRect.width &&
    a.imageRect.height === b.imageRect.height
  );
}

export function App() {
  const [session, setSession] = useState<SessionInfo | null>(null);
  const [selectedImagePath, setSelectedImagePath] = useState<string | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [annotations, setAnnotations] = useState<Annotation[]>([]);
  const [fatalLoadError, setFatalLoadError] = useState<string | null>(null);
  const [annotationLoadError, setAnnotationLoadError] = useState<string | null>(null);
  const [imageUnavailable, setImageUnavailable] = useState(false);
  const [didLoadInitialData, setDidLoadInitialData] = useState(false);
  const [newestAnnotationId, setNewestAnnotationId] = useState<string | null>(null);
  const [selectedAnnotationId, setSelectedAnnotationId] = useState<string | null>(null);
  const [hoveredAnnotationId, setHoveredAnnotationId] = useState<string | null>(null);
  const [commentsVisible, setCommentsVisible] = useState(true);
  const [pendingPlacementId, setPendingPlacementId] = useState<string | null>(null);
  const [staleDismissed, setStaleDismissed] = useState(false);
  const [viewportStackedLayout, setViewportStackedLayout] = useState(readStackedLayout);
  const [forcedStackedLayout, setForcedStackedLayout] = useState(false);
  const effectiveStackedLayout = viewportStackedLayout || forcedStackedLayout;
  const [exitingCards, setExitingCards] = useState<Record<string, ExitingCard>>({});
  const [enteringCardIds, setEnteringCardIds] = useState<Record<string, true>>({});
  const [canvasGeometry, setCanvasGeometry] = useState<CanvasGeometry>(EMPTY_GEOMETRY);
  const [layoutTick, setLayoutTick] = useState(0);
  const [cardLayout, setCardLayout] = useState<Record<string, PositionedCard>>({});

  const cardSizeByIdRef = useRef<Record<string, CardSize>>({});
  const cardElementByIdRef = useRef<Map<string, HTMLElement>>(new Map());
  const cardResizeObserverRef = useRef<ResizeObserver | null>(null);
  const layoutFrameRef = useRef<number | null>(null);
  const loadRequestIdRef = useRef(0);
  const zoomActionsRef = useRef<ImageCanvasZoomActions | null>(null);
  const annotationsRef = useRef<Annotation[]>([]);
  const commentHistoryTimerRef = useRef<number | null>(null);
  const pushHistoryRef = useRef<(next: Annotation[]) => void>(() => {});
  const resetHistoryRef = useRef<(next: Annotation[]) => void>(() => {});
  const selectedImagePathRef = useRef<string | null>(null);
  const imageSelectChainRef = useRef<Promise<void>>(Promise.resolve());

  const setAnnotationsState = useCallback((next: Annotation[]) => {
    annotationsRef.current = next;
    setAnnotations(next);
  }, []);

  const clearPendingCommentHistoryPush = useCallback(() => {
    if (commentHistoryTimerRef.current !== null) {
      window.clearTimeout(commentHistoryTimerRef.current);
      commentHistoryTimerRef.current = null;
    }
  }, []);

  const resetPerImageState = useCallback(() => {
    clearPendingCommentHistoryPush();
    setMeta(null);
    setAnnotationsState([]);
    resetHistoryRef.current([]);
    setSelectedAnnotationId(null);
    setHoveredAnnotationId(null);
    setPendingPlacementId(null);
    setNewestAnnotationId(null);
    setExitingCards({});
    setEnteringCardIds({});
    setCardLayout({});
    setCanvasGeometry(EMPTY_GEOMETRY);
    setImageUnavailable(false);
    setStaleDismissed(false);
    setFatalLoadError(null);
    setAnnotationLoadError(null);
    setDidLoadInitialData(false);
    setForcedStackedLayout(false);
    setLayoutTick((current) => current + 1);
    cardSizeByIdRef.current = {};
    cardElementByIdRef.current.clear();
  }, [clearPendingCommentHistoryPush, setAnnotationsState]);

  const loadImageData = useCallback(async (path: string) => {
    const requestId = loadRequestIdRef.current + 1;
    loadRequestIdRef.current = requestId;

    try {
      const [metaResponse, annotationsResponse] = await Promise.all([getMeta(path), getAnnotations(path)]);
      if (loadRequestIdRef.current !== requestId) {
        return;
      }

      setMeta(metaResponse);
      setAnnotationsState(annotationsResponse.annotations);
      resetHistoryRef.current(annotationsResponse.annotations);
      setFatalLoadError(null);

      const warning =
        metaResponse.annotationLoadError || annotationsResponse.annotationLoadError || null;
      setAnnotationLoadError(warning);
    } catch (error) {
      if (loadRequestIdRef.current !== requestId) {
        return;
      }

      const message = error instanceof Error ? error.message : "Failed to load image data";
      setFatalLoadError(message);
      setAnnotationLoadError(null);
    } finally {
      if (loadRequestIdRef.current === requestId) {
        setDidLoadInitialData(true);
      }
    }
  }, [setAnnotationsState]);

  useEffect(() => {
    let canceled = false;

    const loadSessionData = async () => {
      try {
        const sessionResponse = await getSession();
        if (canceled) {
          return;
        }

        const initialPath = sessionResponse.initialImage;
        setSession(sessionResponse);
        resetPerImageState();
        setSelectedImagePath(initialPath);
        await loadImageData(initialPath);
      } catch (error) {
        if (canceled) {
          return;
        }

        const message = error instanceof Error ? error.message : "Failed to load image data";
        setFatalLoadError(message);
        setAnnotationLoadError(null);
        setDidLoadInitialData(true);
      }
    };

    void loadSessionData();
    return () => {
      canceled = true;
      loadRequestIdRef.current += 1;
    };
  }, [loadImageData, resetPerImageState]);

  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return;
    }

    const media = window.matchMedia("(max-width: 960px)");
    const handleChange = () => {
      setViewportStackedLayout(media.matches);
    };

    handleChange();

    if (typeof media.addEventListener === "function") {
      media.addEventListener("change", handleChange);
      return () => {
        media.removeEventListener("change", handleChange);
      };
    }

    media.addListener(handleChange);
    return () => {
      media.removeListener(handleChange);
    };
  }, []);

  const queueLayoutTick = useCallback(() => {
    if (layoutFrameRef.current !== null) {
      return;
    }
    layoutFrameRef.current = window.requestAnimationFrame(() => {
      layoutFrameRef.current = null;
      setLayoutTick((current) => current + 1);
    });
  }, []);

  useEffect(() => {
    return () => {
      if (layoutFrameRef.current !== null) {
        window.cancelAnimationFrame(layoutFrameRef.current);
      }
    };
  }, []);

  useEffect(() => {
    return () => {
      clearPendingCommentHistoryPush();
    };
  }, [clearPendingCommentHistoryPush]);

  useEffect(() => {
    if (typeof ResizeObserver === "undefined") {
      return;
    }

    const observer = new ResizeObserver((entries) => {
      let changed = false;
      for (const entry of entries) {
        const element = entry.target as HTMLElement;
        const annotationId = element.dataset.annotationId;
        if (!annotationId) {
          continue;
        }

        const width = Math.round(entry.contentRect.width);
        const height = Math.round(entry.contentRect.height);
        const current = cardSizeByIdRef.current[annotationId];

        if (!current || current.width !== width || current.height !== height) {
          cardSizeByIdRef.current[annotationId] = { width, height };
          changed = true;
        }
      }
      if (changed) {
        queueLayoutTick();
      }
    });

    cardResizeObserverRef.current = observer;
    for (const element of cardElementByIdRef.current.values()) {
      observer.observe(element);
    }

    return () => {
      observer.disconnect();
      cardResizeObserverRef.current = null;
    };
  }, [queueLayoutTick]);

  useEffect(() => {
    cardSizeByIdRef.current = {};
    queueLayoutTick();
  }, [effectiveStackedLayout, queueLayoutTick]);

  const handleZoomActionsChange = useCallback((actions: ImageCanvasZoomActions | null) => {
    zoomActionsRef.current = actions;
  }, []);

  const applyHistorySnapshot = useCallback(
    (nextAnnotations: Annotation[]) => {
      clearPendingCommentHistoryPush();
      setAnnotationsState(nextAnnotations);
      const activeIds = new Set(nextAnnotations.map((annotation) => annotation.id));
      setSelectedAnnotationId((current) => (current && activeIds.has(current) ? current : null));
      setHoveredAnnotationId((current) => (current && activeIds.has(current) ? current : null));
      setPendingPlacementId((current) => (current && activeIds.has(current) ? current : null));
      setNewestAnnotationId((current) => (current && activeIds.has(current) ? current : null));
      setExitingCards({});
      setEnteringCardIds({});
      queueLayoutTick();
    },
    [clearPendingCommentHistoryPush, queueLayoutTick, setAnnotationsState]
  );

  const canEdit =
    selectedImagePath !== null &&
    didLoadInitialData &&
    fatalLoadError === null &&
    annotationLoadError === null &&
    !imageUnavailable;
  const { push: pushHistory, reset: resetHistory } = useUndoRedo<Annotation[]>({
    enabled: canEdit,
    maxDepth: 50,
    onApply: applyHistorySnapshot
  });

  useEffect(() => {
    pushHistoryRef.current = pushHistory;
    resetHistoryRef.current = resetHistory;
  }, [pushHistory, resetHistory]);

  const autoSave = useAutoSave(annotations, {
    enabled: canEdit,
    path: selectedImagePath,
    resetKey: selectedImagePath
  });

  useEffect(() => {
    selectedImagePathRef.current = selectedImagePath;
  }, [selectedImagePath]);

  const selectImageWithFlush = useCallback(
    (path: string) => {
      const run = async () => {
        if (path === selectedImagePathRef.current) {
          return;
        }

        if (autoSave.isDirty || autoSave.isSaving) {
          const flushed = await autoSave.flush();
          if (!flushed) {
            return;
          }
        }

        zoomActionsRef.current?.resetZoom();
        resetPerImageState();
        setSelectedImagePath(path);
        selectedImagePathRef.current = path;
        await loadImageData(path);
      };

      imageSelectChainRef.current = imageSelectChainRef.current.then(run, run);
      return imageSelectChainRef.current;
    },
    [autoSave, loadImageData, resetPerImageState]
  );

  useEffect(() => {
    if (!autoSave.isDirty && !autoSave.isSaving) {
      return;
    }

    const handleBeforeUnload = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => {
      window.removeEventListener("beforeunload", handleBeforeUnload);
    };
  }, [autoSave.isDirty, autoSave.isSaving]);

  const showStaleWarning = useMemo(() => {
    if (!meta || staleDismissed) {
      return false;
    }
    if (meta.storedWidth <= 0 || meta.storedHeight <= 0) {
      return false;
    }
    return meta.storedWidth !== meta.width || meta.storedHeight !== meta.height;
  }, [meta, staleDismissed]);

  const handleDelete = useCallback(
    (id: string, options: DeleteOptions = {}) => {
      if (!canEdit) {
        return;
      }

      const currentAnnotations = annotationsRef.current;
      const animateExit = options.animateExit ?? true;
      const removedIndex = currentAnnotations.findIndex((annotation) => annotation.id === id);
      if (removedIndex === -1) {
        return;
      }
      const removed = currentAnnotations[removedIndex];
      const nextAnnotations = currentAnnotations.filter((annotation) => annotation.id !== id);

      clearPendingCommentHistoryPush();
      setAnnotationsState(nextAnnotations);
      pushHistoryRef.current(nextAnnotations);
      setSelectedAnnotationId((current) => (current === id ? null : current));
      setHoveredAnnotationId((current) => (current === id ? null : current));
      setPendingPlacementId((current) => (current === id ? null : current));
      setNewestAnnotationId((current) => (current === id ? null : current));
      setEnteringCardIds((current) => withoutKey(current, id));

      if (animateExit) {
        setExitingCards((current) => ({
          ...current,
          [id]: {
            annotation: removed,
            index: removedIndex
          }
        }));
      } else {
        setExitingCards((current) => withoutKey(current, id));
      }

      queueLayoutTick();
    },
    [canEdit, clearPendingCommentHistoryPush, queueLayoutTick, setAnnotationsState]
  );

  const handleAddAnnotation = useCallback(
    (x: number, y: number) => {
      if (!canEdit) {
        return;
      }

      const currentAnnotations = annotationsRef.current;
      const existingIds = new Set(currentAnnotations.map((annotation) => annotation.id));
      Object.keys(exitingCards).forEach((id) => existingIds.add(id));
      const nextAnnotation: Annotation = {
        id: generateShortId(existingIds),
        x,
        y,
        comment: ""
      };

      let nextAnnotations = currentAnnotations;
      if (pendingPlacementId) {
        const pending = currentAnnotations.find((annotation) => annotation.id === pendingPlacementId);
        if (pending && pending.comment.trim().length === 0) {
          nextAnnotations = currentAnnotations.filter((annotation) => annotation.id !== pendingPlacementId);
          setExitingCards((current) => withoutKey(current, pendingPlacementId));
          setEnteringCardIds((current) => withoutKey(current, pendingPlacementId));
        }
      }

      const finalAnnotations = [...nextAnnotations, nextAnnotation];
      clearPendingCommentHistoryPush();
      setAnnotationsState(finalAnnotations);
      pushHistoryRef.current(finalAnnotations);
      setExitingCards((current) => withoutKey(current, nextAnnotation.id));
      setEnteringCardIds((current) => ({ ...current, [nextAnnotation.id]: true }));
      setNewestAnnotationId(nextAnnotation.id);
      setSelectedAnnotationId(nextAnnotation.id);
      setHoveredAnnotationId(null);
      setPendingPlacementId(nextAnnotation.id);
      queueLayoutTick();
    },
    [
      canEdit,
      clearPendingCommentHistoryPush,
      exitingCards,
      pendingPlacementId,
      queueLayoutTick,
      setAnnotationsState
    ]
  );

  const handleCommentChange = useCallback(
    (id: string, comment: string) => {
      if (!canEdit) {
        return;
      }

      const nextAnnotations = annotationsRef.current.map((annotation) =>
        annotation.id === id ? { ...annotation, comment } : annotation
      );
      setAnnotationsState(nextAnnotations);
      setPendingPlacementId((current) => (current === id ? null : current));
      clearPendingCommentHistoryPush();
      commentHistoryTimerRef.current = window.setTimeout(() => {
        pushHistoryRef.current(nextAnnotations);
        commentHistoryTimerRef.current = null;
      }, COMMENT_HISTORY_DEBOUNCE_MS);
      queueLayoutTick();
    },
    [canEdit, clearPendingCommentHistoryPush, queueLayoutTick, setAnnotationsState]
  );

  const handleCardElementRef = useCallback(
    (id: string, element: HTMLElement | null) => {
      const previous = cardElementByIdRef.current.get(id);
      if (previous && previous !== element) {
        cardResizeObserverRef.current?.unobserve(previous);
      }

      if (!element) {
        cardElementByIdRef.current.delete(id);
        delete cardSizeByIdRef.current[id];
        queueLayoutTick();
        return;
      }

      if (previous === element) {
        return;
      }

      cardElementByIdRef.current.set(id, element);
      cardResizeObserverRef.current?.observe(element);

      const rect = element.getBoundingClientRect();
      cardSizeByIdRef.current[id] = {
        width: Math.round(rect.width),
        height: Math.round(rect.height)
      };
      queueLayoutTick();
    },
    [queueLayoutTick]
  );

  const cardsToRender = useMemo(() => {
    const activeIds = new Set(annotations.map((annotation) => annotation.id));
    const activeCards = annotations.map((annotation, index) => ({
      annotation,
      index,
      isExiting: false
    }));

    const exitCards = Object.values(exitingCards)
      .filter((card) => !activeIds.has(card.annotation.id))
      .sort((a, b) => a.index - b.index)
      .map((card) => ({
        annotation: card.annotation,
        index: card.index,
        isExiting: true
      }));

    return [...activeCards, ...exitCards];
  }, [annotations, exitingCards]);

  const isAnnotationVisible = useCallback(
    (annotationId: string) => {
      if (commentsVisible) {
        return true;
      }

      return (
        annotationId === selectedAnnotationId ||
        annotationId === pendingPlacementId ||
        annotationId === newestAnnotationId
      );
    },
    [commentsVisible, newestAnnotationId, pendingPlacementId, selectedAnnotationId]
  );

  const visibleMarkerIds = useMemo(() => {
    const ids = new Set<string>();
    for (const annotation of annotations) {
      if (isAnnotationVisible(annotation.id)) {
        ids.add(annotation.id);
      }
    }
    return ids;
  }, [annotations, isAnnotationVisible]);

  const cardsInView = useMemo(
    () => cardsToRender.filter((card) => isAnnotationVisible(card.annotation.id)),
    [cardsToRender, isAnnotationVisible]
  );

  // Track the last geometry observed while in desktop (non-stacked) mode.
  // When forcedStackedLayout is active, the geometry changes (image takes full
  // width), so we must use the saved desktop geometry to decide whether cards
  // can fit — otherwise the check oscillates between layouts every frame.
  const desktopGeometryRef = useRef(canvasGeometry);
  if (!forcedStackedLayout && !viewportStackedLayout) {
    desktopGeometryRef.current = canvasGeometry;
  }

  useEffect(() => {
    if (
      !meta ||
      cardsInView.length === 0 ||
      canvasGeometry.canvasBounds.width <= 0 ||
      canvasGeometry.canvasBounds.height <= 0 ||
      canvasGeometry.imageRect.width <= 0 ||
      canvasGeometry.imageRect.height <= 0
    ) {
      setCardLayout({});
      return;
    }

    if (viewportStackedLayout) {
      setCardLayout({});
      return;
    }

    // Always use desktop geometry for the layout check to avoid oscillation.
    const geo = desktopGeometryRef.current;
    const anchors = cardsInView.map(({ annotation }) => ({
      id: annotation.id,
      x: geo.imageRect.left + (annotation.x / meta.width) * geo.imageRect.width,
      y: geo.imageRect.top + (annotation.y / meta.height) * geo.imageRect.height
    }));

    const nextLayout = layoutCommentCards(anchors, cardSizeByIdRef.current, geo, {
      minGap: 14,
      defaultCardSize: { width: 250, height: 130 }
    });
    if (!nextLayout) {
      setForcedStackedLayout(true);
      setCardLayout({});
      return;
    }

    setForcedStackedLayout(false);
    setCardLayout(nextLayout);
  }, [
    canvasGeometry,
    cardsInView,
    viewportStackedLayout,
    layoutTick,
    meta
  ]);

  useEffect(() => {
    if (!newestAnnotationId) {
      return;
    }

    const timeout = window.setTimeout(() => {
      setNewestAnnotationId((current) => (current === newestAnnotationId ? null : current));
    }, 450);

    return () => {
      window.clearTimeout(timeout);
    };
  }, [newestAnnotationId]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      const zoomActions = zoomActionsRef.current;
      if (zoomActions && (event.metaKey || event.ctrlKey) && !event.altKey) {
        if (event.key === "=" || event.key === "+") {
          event.preventDefault();
          zoomActions.zoomIn();
          return;
        }
        if (event.key === "-" || event.key === "_") {
          event.preventDefault();
          zoomActions.zoomOut();
          return;
        }
        if (event.key === "0") {
          event.preventDefault();
          zoomActions.resetZoom();
          return;
        }
      }

      if (event.key === "Escape") {
        if (pendingPlacementId) {
          handleDelete(pendingPlacementId, { animateExit: false });
        } else {
          setSelectedAnnotationId(null);
        }
        return;
      }

      if (isEditableElement(document.activeElement)) {
        return;
      }

      if ((event.key === "[" || event.key === "]") && session?.mode === "directory" && selectedImagePath) {
        const files = session.files ?? [];
        if (files.length <= 1) {
          return;
        }

        const selectedIndex = files.findIndex((file) => file.path === selectedImagePath);
        if (selectedIndex === -1) {
          return;
        }

        const nextIndex = event.key === "]" ? selectedIndex + 1 : selectedIndex - 1;
        if (nextIndex < 0 || nextIndex >= files.length) {
          return;
        }

        event.preventDefault();
        void selectImageWithFlush(files[nextIndex].path);
        return;
      }

      if (!selectedAnnotationId) {
        return;
      }

      if (!canEdit) {
        return;
      }

      if (event.key === "Delete" || event.key === "Backspace") {
        event.preventDefault();
        handleDelete(selectedAnnotationId);
        return;
      }

      if (!meta) {
        return;
      }

      const dx = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
      const dy = event.key === "ArrowUp" ? -1 : event.key === "ArrowDown" ? 1 : 0;
      if (dx === 0 && dy === 0) {
        return;
      }

      event.preventDefault();
      const nextAnnotations = annotationsRef.current.map((annotation) => {
        if (annotation.id !== selectedAnnotationId) {
          return annotation;
        }

        const point = nudge(annotation.x, annotation.y, dx, dy, meta.width, meta.height);
        return {
          ...annotation,
          ...point
        };
      });
      clearPendingCommentHistoryPush();
      setAnnotationsState(nextAnnotations);
      pushHistoryRef.current(nextAnnotations);
      queueLayoutTick();
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [
    canEdit,
    clearPendingCommentHistoryPush,
    handleDelete,
    selectImageWithFlush,
    meta,
    pendingPlacementId,
    queueLayoutTick,
    selectedImagePath,
    selectedAnnotationId,
    session,
    setAnnotationsState
  ]);

  useEffect(() => {
    if (!commentsVisible) {
      setHoveredAnnotationId(null);
    }
  }, [commentsVisible]);

  const cardLayer = cardsInView.map((card) => {
    const isExiting = card.isExiting;
    const isEntering = Boolean(enteringCardIds[card.annotation.id]) && !isExiting;
    const layout = cardLayout[card.annotation.id];
    const style = effectiveStackedLayout
      ? undefined
      : {
          left: `${Math.round(layout?.left ?? 0)}px`,
          top: `${Math.round(layout?.top ?? 0)}px`
        };

    return (
      <CommentCard
        key={card.annotation.id}
        annotation={card.annotation}
        index={card.index}
        style={style}
        disabled={!canEdit || isExiting}
        isSelected={!isExiting && card.annotation.id === selectedAnnotationId}
        isHovered={!isExiting && card.annotation.id === hoveredAnnotationId}
        isEntering={isEntering}
        isExiting={isExiting}
        isStackedLayout={effectiveStackedLayout}
        onCommentChange={handleCommentChange}
        onDelete={(id) => handleDelete(id)}
        onSelect={setSelectedAnnotationId}
        onEntryAnimationEnd={(id) => setEnteringCardIds((current) => withoutKey(current, id))}
        onExitAnimationEnd={(id) => setExitingCards((current) => withoutKey(current, id))}
        onElementRef={handleCardElementRef}
        onMouseEnter={() => {
          if (!isExiting) {
            setHoveredAnnotationId(card.annotation.id);
          }
        }}
        onMouseLeave={() => {
          if (!isExiting) {
            setHoveredAnnotationId(null);
          }
        }}
      />
    );
  });

  const imageSrc = selectedImagePath ? `/api/image?path=${encodeURIComponent(selectedImagePath)}` : "/api/image";

  const shell = (
    <>
      <header className="top-bar">
        <div>
          <h1>Pici Annotate</h1>
          <p>{selectedImagePath ?? meta?.image ?? "Loading image..."}</p>
        </div>
        <div className="top-bar-actions">
          <button
            type="button"
            className="visibility-toggle"
            aria-label={commentsVisible ? "Hide comments" : "Show comments"}
            aria-pressed={commentsVisible}
            onClick={() => {
              setCommentsVisible((current) => !current);
              queueLayoutTick();
            }}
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
          <SaveIndicator
            status={autoSave.status}
            errorMessage={autoSave.errorMessage}
            onRetry={() => {
              void autoSave.retry();
            }}
          />
        </div>
      </header>

      {fatalLoadError ? (
        <section className="error-panel" role="alert">
          <h2>Unable to load image data</h2>
          <p>{fatalLoadError}</p>
        </section>
      ) : null}

      {annotationLoadError && meta ? (
        <section className="annotation-warning-panel" role="status">
          <p>
            Existing annotations could not be loaded. The file may be malformed. Editing is disabled
            to prevent data loss.
          </p>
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
            imageSrc={imageSrc}
            annotations={annotations}
            naturalWidth={meta.width}
            naturalHeight={meta.height}
            newestAnnotationId={newestAnnotationId}
            selectedId={selectedAnnotationId}
            hoveredId={hoveredAnnotationId}
            visibleMarkerIds={visibleMarkerIds}
            isStackedLayout={effectiveStackedLayout}
            editable={canEdit}
            emptyStateVisible={canEdit && annotations.length === 0}
            cards={cardLayer}
            onAddAnnotation={handleAddAnnotation}
            onSelectAnnotation={setSelectedAnnotationId}
            onHoverAnnotation={setHoveredAnnotationId}
            onMarkerAnimationEnd={(id) => setNewestAnnotationId((current) => (current === id ? null : current))}
            onGeometryChange={(nextGeometry) => {
              setCanvasGeometry((current) => {
                if (sameGeometry(current, nextGeometry)) {
                  return current;
                }
                queueLayoutTick();
                return nextGeometry;
              });
            }}
            onImageError={() => setImageUnavailable(true)}
            onZoomActionsChange={handleZoomActionsChange}
          />
        ) : (
          <section className="canvas-placeholder">
            <p>Loading image...</p>
          </section>
        )}
      </section>

      {imageUnavailable ? (
        <section className="error-panel" role="alert">
          <h2>Image unavailable</h2>
          <p>The source image could not be loaded. Editing is disabled.</p>
        </section>
      ) : null}
    </>
  );

  if (session?.mode === "directory") {
    return (
      <div className="app-layout">
        <DirectorySidebar
          files={session.files ?? []}
          currentPath={selectedImagePath}
          onSelect={(path) => {
            void selectImageWithFlush(path);
          }}
        />
        <main className="app-shell">{shell}</main>
      </div>
    );
  }

  return <main className="app-shell">{shell}</main>;
}
