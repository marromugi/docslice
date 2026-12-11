import { useEffect, useState } from "react";
import { readProgress } from "@/lib/documents/readProgress";
import type { ProgressState } from "./type";

/** How long after one answer the progress is read again, in milliseconds. */
const refreshInterval = 2000;

/** Reads the document's progress while the component is on screen, and again refreshInterval after each answer, so
 * one read is out at a time. */
export function useProgress(id: number): ProgressState {
  const [progress, setProgress] = useState<ProgressState>({ status: "loading" });
  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    const read = () => {
      readProgress(id, controller.signal).then(
        (result) => {
          if (controller.signal.aborted) return;
          setProgress(result.ok ? { status: "loaded", progress: result.progress } : { status: "failed", failure: result.failure });
          timer = setTimeout(read, refreshInterval);
        },
        (error: unknown) => {
          if (controller.signal.aborted) return;
          // Thrown from the updater so it surfaces at render, where the error boundary shows it.
          setProgress(() => {
            throw new Error(`reading the progress of document ${String(id)} failed in a way readProgress does not return`, { cause: error });
          });
        },
      );
    };
    read();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [id]);
  return progress;
}
