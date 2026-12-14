import type { Document } from "@/lib/documents/parseDocument";

/** Why the document list couldn't be had. */
export type ListFailure = "unreachable" | "refused" | "server" | "malformed";

export type ListResult = { ok: true; documents: Document[] } | { ok: false; failure: ListFailure };
