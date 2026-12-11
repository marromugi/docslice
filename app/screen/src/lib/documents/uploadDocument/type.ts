import type { Document } from "@/lib/documents/parseDocument";

/** Why an upload didn't add a document. */
export type UploadFailure = "unreachable" | "refused" | "unsupported" | "too-large" | "server" | "malformed";

/** A document added, or the one already in the list with the same content (`created` false). */
export type UploadResult = { ok: true; document: Document; created: boolean } | { ok: false; failure: UploadFailure };
