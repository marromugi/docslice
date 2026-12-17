import type { Document } from "@/lib/documents/parseDocument";
import type { UploadFailure } from "@/lib/documents/uploadDocument";

/** Where the last upload got to. `several` is a drop of more than one file, which is not sent. */
export type UploadState =
  | { status: "idle" }
  | { status: "uploading"; name: string }
  | { status: "added"; document: Document; created: boolean; queued: boolean }
  | { status: "failed"; name: string; failure: UploadFailure }
  | { status: "several" };
