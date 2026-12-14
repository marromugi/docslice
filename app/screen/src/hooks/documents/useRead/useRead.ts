import { useEffect, useState } from "react";
import type { Read } from "@/lib/documents/getJson";
import type { ReadState } from "./type";

/** Reads with read once the component is on screen, and again each time read changes. Until the answer to the
 * current read arrives it says loading; an earlier read's answer is dropped. read keeps its identity between renders
 * (useCallback), or it reads on every render. */
export function useRead<T>(read: (signal: AbortSignal) => Promise<Read<T>>): ReadState<T> {
  const [answered, setAnswered] = useState<{ read: typeof read; state: ReadState<T> } | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    read(controller.signal).then(
      (result) => {
        if (controller.signal.aborted) return;
        setAnswered({ read, state: result.ok ? { status: "loaded", value: result.value } : { status: "failed", failure: result.failure } });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        // Thrown from the updater so it surfaces at render, where the error boundary shows it.
        setAnswered(() => {
          throw new Error("a read from the app failed in a way it does not return", { cause: error });
        });
      },
    );
    return () => {
      controller.abort();
    };
  }, [read]);
  return answered !== null && answered.read === read ? answered.state : { status: "loading" };
}
