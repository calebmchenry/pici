import { useEffect, useRef, useState } from "preact/hooks";
import { putAnnotations } from "../lib/api";
import type { Annotation, SaveStatus } from "../types";

interface UseAutoSaveOptions {
  enabled: boolean;
  path?: string | null;
  resetKey?: string | null;
}

export function useAutoSave(annotations: Annotation[], options: UseAutoSaveOptions): SaveStatus {
  const [status, setStatus] = useState<SaveStatus>("saved");
  const armedRef = useRef(false);

  useEffect(() => {
    armedRef.current = false;
    setStatus("saved");
  }, [options.resetKey]);

  useEffect(() => {
    if (!options.enabled) {
      armedRef.current = false;
      setStatus("saved");
      return;
    }

    if (!armedRef.current) {
      armedRef.current = true;
      return;
    }

    setStatus("saving");
    const timeout = window.setTimeout(async () => {
      try {
        await putAnnotations(annotations, options.path ?? undefined);
        setStatus("saved");
      } catch {
        setStatus("error");
      }
    }, 800);

    return () => {
      window.clearTimeout(timeout);
    };
  }, [annotations, options.enabled, options.path]);

  return status;
}
