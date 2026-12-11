import { useEffect, useState } from "react";
import { listDocuments } from "@/lib/documents/listDocuments";
import type { DocumentsState } from "./type";

/** Loads the document list once the component is on screen. */
export function useDocuments(): DocumentsState {
  const [state, setState] = useState<DocumentsState>({ status: "loading" });
  useEffect(() => {
    const controller = new AbortController();
    let ignore = false;
    listDocuments(controller.signal).then(
      (result) => {
        if (ignore) return;
        setState(result.ok ? { status: "loaded", documents: result.documents } : { status: "failed", failure: result.failure });
      },
      (error: unknown) => {
        if (ignore) return;
        // Thrown from the updater so it surfaces at render, where the error boundary shows it.
        setState(() => {
          throw new Error("loading the document list failed in a way listDocuments does not return", { cause: error });
        });
      },
    );
    return () => {
      ignore = true;
      controller.abort();
    };
  }, []);
  return state;
}
