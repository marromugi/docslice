import type { Document, ListFailure } from "@/lib/documents";

export type DocumentsState =
  | { status: "loading" }
  | { status: "loaded"; documents: Document[] }
  | { status: "failed"; failure: ListFailure };
