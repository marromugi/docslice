import { useEffect, useState } from "react";
import { readProgress } from "@/lib/documents/readProgress";
import type { ProgressState } from "./type";

/** How long after one answer the progress is read again, in milliseconds. */
const refreshInterval = 2000;

/** How long a read may go unanswered before it is given up and the app called unreachable, in milliseconds. */
const giveUpAfter = 10000;

/** Reads the document's progress while the component is on screen, and again refreshInterval after each answer, so
 * one read is out at a time. */
export function useProgress(id: number): ProgressState {
  const [progress, setProgress] = useState<ProgressState>({ status: "loading" });
  useEffect(() => {
    const controller = new AbortController();
    let next: ReturnType<typeof setTimeout> | undefined;
    let giveUp: ReturnType<typeof setTimeout> | undefined;
    const read = () => {
      const attempt = new AbortController();
      giveUp = setTimeout(() => {
        attempt.abort();
      }, giveUpAfter);
      const settle = (state: ProgressState) => {
        setProgress(state);
        next = setTimeout(read, refreshInterval);
      };
      readProgress(id, AbortSignal.any([controller.signal, attempt.signal])).then(
        (result) => {
          clearTimeout(giveUp);
          if (controller.signal.aborted) return;
          settle(result.ok ? { status: "loaded", progress: result.progress } : { status: "failed", failure: result.failure });
        },
        (error: unknown) => {
          clearTimeout(giveUp);
          if (controller.signal.aborted) return;
          if (attempt.signal.aborted) {
            settle({ status: "failed", failure: "unreachable" });
            return;
          }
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
      clearTimeout(next);
      clearTimeout(giveUp);
    };
  }, [id]);
  return progress;
}
