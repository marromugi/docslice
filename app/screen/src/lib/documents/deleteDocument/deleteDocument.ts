import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Deletes the document with id, and the app's copy of its file and its WORK folder when the app keeps them. */
export function deleteDocument(id: number): Promise<Written<null>> {
  return writeJson(`api/documents/${String(id)}`, "DELETE", undefined, (answer) => (answer === null ? null : undefined));
}
