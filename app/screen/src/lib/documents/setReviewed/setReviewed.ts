import { isRecord } from "@/lib/documents/isRecord";
import { type Document, parseDocument } from "@/lib/documents/parseDocument";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Marks the document with id reviewed, or takes the mark off. */
export function setReviewed(id: number, reviewed: boolean): Promise<Written<Document>> {
  return writeJson(`api/documents/${String(id)}/reviewed`, "POST", { reviewed }, (answer) => (isRecord(answer) ? parseDocument(answer.document) : undefined));
}
