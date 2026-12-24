import { useCallback, useEffect, useRef, useState } from "react";
import type { Read } from "@/lib/documents/getJson";
import type { UsePolled } from "./type";

/** How long after one answer it is read again, in milliseconds. */
const refreshInterval = 2000;

/** How long a read may go unanswered before it is given up and the app called unreachable, in milliseconds. */
const giveUpAfter = 10000;

/** One value stands for another that reads the same, so what is shown of it is left alone. */
function same(a: unknown, b: unknown): boolean {
  const plain = (_: string, value: unknown) => (value instanceof Map ? [...value] : value);
  return JSON.stringify(a, plain) === JSON.stringify(b, plain);
}

/** Reads with read while the component is on screen, and again refreshInterval after each answer, so one read is out at
 * a time. A value read stays while later reads fail. read keeps its identity between renders (useCallback); a new one
 * starts afresh. */
export function usePolled<T>(read: (signal: AbortSignal) => Promise<Read<T>>): UsePolled<T> {
  const [got, setGot] = useState<{ read: typeof read; value: T | undefined; failure: UsePolled<T>["failure"] } | null>(null);
  const changes = useRef(0);
  const change = useCallback(
    (value: T) => {
      changes.current += 1;
      setGot({ read, value, failure: null });
    },
    [read],
  );
  useEffect(() => {
    const controller = new AbortController();
    let next: ReturnType<typeof setTimeout> | undefined;
    let giveUp: ReturnType<typeof setTimeout> | undefined;
    const ask = () => {
      const attempt = new AbortController();
      const before = changes.current;
      giveUp = setTimeout(() => {
        attempt.abort();
      }, giveUpAfter);
      const settle = (result: Read<T>) => {
        next = setTimeout(ask, refreshInterval);
        if (before !== changes.current) return; // read before the change: the next one tells
        setGot((last) => {
          const was = last?.read === read ? last : { read, value: undefined, failure: null };
          if (!result.ok) return was.failure === result.failure ? was : { ...was, failure: result.failure };
          if (was.value === undefined || !same(was.value, result.value)) return { read, value: result.value, failure: null };
          return was.failure === null ? was : { ...was, failure: null };
        });
      };
      read(AbortSignal.any([controller.signal, attempt.signal])).then(
        (result) => {
          clearTimeout(giveUp);
          if (!controller.signal.aborted) settle(result);
        },
        (error: unknown) => {
          clearTimeout(giveUp);
          if (controller.signal.aborted) return;
          if (attempt.signal.aborted) {
            settle({ ok: false, failure: "unreachable" });
            return;
          }
          // Thrown from the updater so it surfaces at render, where the error boundary shows it.
          setGot(() => {
            throw new Error("a read from the app failed in a way it does not return", { cause: error });
          });
        },
      );
    };
    ask();
    return () => {
      controller.abort();
      clearTimeout(next);
      clearTimeout(giveUp);
    };
  }, [read]);
  const now = got?.read === read ? got : null;
  return { value: now?.value, failure: now?.failure ?? null, change };
}
