import { isRecord } from "@/lib/documents/isRecord";
import { type Document, parseDocument } from "@/lib/documents/parseDocument";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Files the document with id in folder, "" taking it out of any. Nothing on disk moves. */
export function setFolder(id: number, folder: string): Promise<Written<Document>> {
  return writeJson(`api/documents/${String(id)}/folder`, "POST", { folder }, (answer) => (isRecord(answer) ? parseDocument(answer.document) : undefined));
}
