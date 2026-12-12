import { useCallback } from "react";
import { type ReadState, useRead } from "@/hooks/documents/useRead";
import { type DocumentPages, readDocument } from "@/lib/documents/readDocument";

/** The document with id and its pages, read from the app. */
export function useDocument(id: number): ReadState<DocumentPages> {
  const read = useCallback((signal: AbortSignal) => readDocument(id, signal), [id]);
  return useRead(read);
}
