import { useCallback, useEffect, useRef, useState } from "react";
import { listDocuments } from "@/lib/documents/listDocuments";
import type { DocumentsState } from "./type";

/** Loads the document list once the component is on screen, and again on reload. The answer to the last load asked
 * is the one shown; an earlier one that arrives after it is dropped. */
export function useDocuments(): { documents: DocumentsState; reload: () => void } {
  const [documents, setDocuments] = useState<DocumentsState>({ status: "loading" });
  const latest = useRef(0);
  const load = useCallback((signal: AbortSignal) => {
    latest.current += 1;
    const request = latest.current;
    const current = () => request === latest.current && !signal.aborted;
    listDocuments(signal).then(
      (result) => {
        if (!current()) return;
        setDocuments(result.ok ? { status: "loaded", documents: result.documents } : { status: "failed", failure: result.failure });
      },
      (error: unknown) => {
        if (!current()) return;
        // Thrown from the updater so it surfaces at render, where the error boundary shows it.
        setDocuments(() => {
          throw new Error("loading the document list failed in a way listDocuments does not return", { cause: error });
        });
      },
    );
  }, []);
  useEffect(() => {
    const controller = new AbortController();
    load(controller.signal);
    return () => {
      controller.abort();
    };
  }, [load]);
  const reload = useCallback(() => {
    load(new AbortController().signal);
  }, [load]);
  return { documents, reload };
}
