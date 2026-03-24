import { useCallback, useEffect, useRef, useState } from "preact/hooks";

const MIN_SCALE = 0.1;
const MAX_SCALE = 10;
const PAN_THRESHOLD_PX = 3;
const ZOOM_IN_FACTOR = 1.25;
const ZOOM_OUT_FACTOR = 0.75;

interface ZoomPanState {
  scale: number;
  panX: number;
  panY: number;
}

interface PanSession {
  pointerId: number;
  startX: number;
  startY: number;
  lastX: number;
  lastY: number;
  didPan: boolean;
}

interface UseZoomPanOptions {
  enabled: boolean;
  editable: boolean;
  viewportRef: { current: HTMLElement | null };
}

export type ZoomCursorMode = "crosshair" | "grab" | "grabbing";

export interface ZoomPanActions {
  zoomIn: () => void;
  zoomOut: () => void;
  resetZoom: () => void;
}

export interface UseZoomPanResult extends ZoomPanActions {
  scale: number;
  panX: number;
  panY: number;
  isPanning: boolean;
  isSpaceHeld: boolean;
  transitionEnabled: boolean;
  cursorMode: ZoomCursorMode;
  handleWheel: (event: WheelEvent) => void;
  handlePointerDown: (event: PointerEvent) => void;
  handlePointerMove: (event: PointerEvent) => void;
  handlePointerUp: (event: PointerEvent) => void;
  handlePointerCancel: (event: PointerEvent) => void;
  consumeClickSuppression: () => boolean;
}

const DEFAULT_STATE: ZoomPanState = {
  scale: 1,
  panX: 0,
  panY: 0
};

function clampScale(value: number): number {
  if (value < MIN_SCALE) {
    return MIN_SCALE;
  }
  if (value > MAX_SCALE) {
    return MAX_SCALE;
  }
  return value;
}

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

export function useZoomPan(options: UseZoomPanOptions): UseZoomPanResult {
  const [state, setState] = useState<ZoomPanState>(DEFAULT_STATE);
  const [isPanning, setIsPanningState] = useState(false);
  const [isSpaceHeld, setIsSpaceHeldState] = useState(false);
  const [transitionEnabled, setTransitionEnabled] = useState(false);

  const stateRef = useRef(state);
  const panSessionRef = useRef<PanSession | null>(null);
  const suppressClickRef = useRef(false);
  const isPanningRef = useRef(false);
  const isSpaceHeldRef = useRef(false);

  useEffect(() => {
    stateRef.current = state;
  }, [state]);

  const setIsPanning = useCallback((next: boolean) => {
    if (isPanningRef.current === next) {
      return;
    }
    isPanningRef.current = next;
    setIsPanningState(next);
  }, []);

  const setIsSpaceHeld = useCallback((next: boolean) => {
    if (isSpaceHeldRef.current === next) {
      return;
    }
    isSpaceHeldRef.current = next;
    setIsSpaceHeldState(next);
  }, []);

  const clearPanSession = useCallback(
    (shouldSuppressClick: boolean) => {
      panSessionRef.current = null;
      if (shouldSuppressClick) {
        suppressClickRef.current = true;
      }
      setIsPanning(false);
    },
    [setIsPanning]
  );

  const clearInteractionState = useCallback(() => {
    panSessionRef.current = null;
    suppressClickRef.current = false;
    setIsPanning(false);
    setIsSpaceHeld(false);
  }, [setIsPanning, setIsSpaceHeld]);

  const zoomAt = useCallback(
    (nextScale: number, cursorX: number, cursorY: number, enableTransition: boolean) => {
      setTransitionEnabled(enableTransition);
      setState((current) => {
        if (current.scale === nextScale) {
          return current;
        }

        const scaleRatio = nextScale / current.scale;
        return {
          scale: nextScale,
          panX: cursorX - (cursorX - current.panX) * scaleRatio,
          panY: cursorY - (cursorY - current.panY) * scaleRatio
        };
      });
    },
    []
  );

  const zoomByFactor = useCallback(
    (factor: number) => {
      if (!options.enabled) {
        return;
      }

      const viewport = options.viewportRef.current;
      if (!viewport) {
        return;
      }

      const rect = viewport.getBoundingClientRect();
      const nextScale = clampScale(stateRef.current.scale * factor);
      if (nextScale === stateRef.current.scale) {
        return;
      }

      zoomAt(nextScale, rect.width / 2, rect.height / 2, true);
    },
    [options.enabled, options.viewportRef, zoomAt]
  );

  const resetZoom = useCallback(() => {
    setTransitionEnabled(true);
    setState(DEFAULT_STATE);
    clearPanSession(false);
  }, [clearPanSession]);

  const zoomIn = useCallback(() => {
    zoomByFactor(ZOOM_IN_FACTOR);
  }, [zoomByFactor]);

  const zoomOut = useCallback(() => {
    zoomByFactor(ZOOM_OUT_FACTOR);
  }, [zoomByFactor]);

  const handleWheel = useCallback(
    (event: WheelEvent) => {
      if (!options.enabled) {
        return;
      }

      const viewport = options.viewportRef.current;
      if (!viewport) {
        return;
      }

      event.preventDefault();
      const rect = viewport.getBoundingClientRect();
      const cursorX = event.clientX - rect.left;
      const cursorY = event.clientY - rect.top;
      const nextScale = clampScale(stateRef.current.scale * (1 - event.deltaY * 0.001));

      if (nextScale === stateRef.current.scale) {
        return;
      }

      zoomAt(nextScale, cursorX, cursorY, false);
    },
    [options.enabled, options.viewportRef, zoomAt]
  );

  const handlePointerDown = useCallback(
    (event: PointerEvent) => {
      if (!options.enabled) {
        return;
      }

      const middleMousePan = event.button === 1;
      const spaceDragPan = event.button === 0 && isSpaceHeldRef.current;
      if (!middleMousePan && !spaceDragPan) {
        return;
      }

      const viewport = event.currentTarget as HTMLElement;
      if (typeof viewport.setPointerCapture === "function") {
        viewport.setPointerCapture(event.pointerId);
      }

      panSessionRef.current = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        lastX: event.clientX,
        lastY: event.clientY,
        didPan: false
      };

      setTransitionEnabled(false);
      event.preventDefault();
    },
    [options.enabled]
  );

  const handlePointerMove = useCallback(
    (event: PointerEvent) => {
      if (!options.enabled) {
        return;
      }

      const session = panSessionRef.current;
      if (!session || session.pointerId !== event.pointerId) {
        return;
      }

      const dx = event.clientX - session.lastX;
      const dy = event.clientY - session.lastY;
      session.lastX = event.clientX;
      session.lastY = event.clientY;

      const totalDx = event.clientX - session.startX;
      const totalDy = event.clientY - session.startY;
      if (!session.didPan && Math.hypot(totalDx, totalDy) > PAN_THRESHOLD_PX) {
        session.didPan = true;
        setIsPanning(true);
      }

      if (!session.didPan || (dx === 0 && dy === 0)) {
        return;
      }

      setState((current) => ({
        scale: current.scale,
        panX: current.panX + dx,
        panY: current.panY + dy
      }));
      event.preventDefault();
    },
    [options.enabled, setIsPanning]
  );

  const releasePointerCapture = useCallback((target: EventTarget | null, pointerId: number) => {
    if (!(target instanceof HTMLElement)) {
      return;
    }
    if (typeof target.hasPointerCapture !== "function" || typeof target.releasePointerCapture !== "function") {
      return;
    }
    if (target.hasPointerCapture(pointerId)) {
      target.releasePointerCapture(pointerId);
    }
  }, []);

  const handlePointerUp = useCallback(
    (event: PointerEvent) => {
      const session = panSessionRef.current;
      if (!session || session.pointerId !== event.pointerId) {
        return;
      }

      releasePointerCapture(event.currentTarget, event.pointerId);
      clearPanSession(true);
    },
    [clearPanSession, releasePointerCapture]
  );

  const handlePointerCancel = useCallback(
    (event: PointerEvent) => {
      const session = panSessionRef.current;
      if (!session || session.pointerId !== event.pointerId) {
        return;
      }

      releasePointerCapture(event.currentTarget, event.pointerId);
      clearPanSession(true);
    },
    [clearPanSession, releasePointerCapture]
  );

  useEffect(() => {
    if (!options.enabled) {
      clearInteractionState();
      setTransitionEnabled(false);
      setState(DEFAULT_STATE);
    }
  }, [clearInteractionState, options.enabled]);

  useEffect(() => {
    if (typeof document === "undefined") {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.code !== "Space") {
        return;
      }
      if (!options.enabled) {
        return;
      }
      if (isEditableElement(document.activeElement)) {
        return;
      }

      event.preventDefault();
      setIsSpaceHeld(true);
    };

    const handleKeyUp = (event: KeyboardEvent) => {
      if (event.code !== "Space") {
        return;
      }
      setIsSpaceHeld(false);
    };

    const handleBlur = () => {
      clearInteractionState();
    };

    const handleVisibilityChange = () => {
      if (document.visibilityState === "hidden") {
        clearInteractionState();
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    document.addEventListener("keyup", handleKeyUp);
    document.addEventListener("visibilitychange", handleVisibilityChange);
    window.addEventListener("blur", handleBlur);

    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.removeEventListener("keyup", handleKeyUp);
      document.removeEventListener("visibilitychange", handleVisibilityChange);
      window.removeEventListener("blur", handleBlur);
    };
  }, [clearInteractionState, options.enabled, setIsSpaceHeld]);

  const consumeClickSuppression = useCallback(() => {
    if (isPanningRef.current) {
      return true;
    }

    if (suppressClickRef.current) {
      suppressClickRef.current = false;
      return true;
    }

    return false;
  }, []);

  const cursorMode: ZoomCursorMode = isPanning
    ? "grabbing"
    : isSpaceHeld
      ? "grab"
      : options.editable
        ? "crosshair"
        : "grab";

  return {
    scale: state.scale,
    panX: state.panX,
    panY: state.panY,
    isPanning,
    isSpaceHeld,
    transitionEnabled,
    cursorMode,
    zoomIn,
    zoomOut,
    resetZoom,
    handleWheel,
    handlePointerDown,
    handlePointerMove,
    handlePointerUp,
    handlePointerCancel,
    consumeClickSuppression
  };
}
