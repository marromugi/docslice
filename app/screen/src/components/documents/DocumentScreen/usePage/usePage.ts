import { useCallback } from "react";
import { type ReadState, useRead } from "@/hooks/documents/useRead";
import { type Page, readPage } from "@/lib/documents/readPage";

/** Page n of the document with id, read from the app. The screen only reads it: it is a copy of the WORK folder. */
export function usePage(id: number, n: number): ReadState<Page> {
  const read = useCallback((signal: AbortSignal) => readPage(id, n, signal), [id, n]);
  return useRead(read);
}
