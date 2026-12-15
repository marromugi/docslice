import type { Document } from "@/lib/documents/parseDocument";

/** The documents filed in one folder; `folder` is empty for those in none. */
export type FolderGroup = { folder: string; documents: Document[] };
