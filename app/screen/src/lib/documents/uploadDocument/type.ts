import type { Document } from "@/lib/documents/parseDocument";

/** Why an upload didn't add a document. */
export type UploadFailure = "unreachable" | "refused" | "unsupported" | "too-large" | "server" | "malformed";

/** A document added, or the one of its name already in the folder (`created` false), and whether the app queued its
 * slicing for herdr. */
export type UploadResult = { ok: true; document: Document; created: boolean; queued: boolean } | { ok: false; failure: UploadFailure };
