import type { ListFailure } from "@/lib/documents/listDocuments";
import type { Document } from "@/lib/documents/parseDocument";

export type DocumentsState =
  | { status: "loading" }
  | { status: "loaded"; documents: Document[] }
  | { status: "failed"; failure: ListFailure };
