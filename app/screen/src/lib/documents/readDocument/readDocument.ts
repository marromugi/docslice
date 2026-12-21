import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseDocument } from "@/lib/documents/parseDocument";
import { parseList } from "@/lib/documents/parseList";
import { parseProgress } from "@/lib/documents/readProgress";
import type { DocumentPages, PageSummary } from "./type";

function parsePageSummary(item: unknown): PageSummary | undefined {
  if (!isRecord(item)) return undefined;
  const { n, name, title, hidden, left, ratio, written, drafts, questions } = item;
  if (!isWholeNumber(n, 1) || typeof name !== "string" || typeof title !== "string" || typeof hidden !== "boolean" || typeof left !== "boolean") return undefined;
  if (typeof ratio !== "number" || !(ratio > 0) || typeof written !== "boolean") return undefined;
  if (!isWholeNumber(drafts, 0) || !isWholeNumber(questions, 0)) return undefined;
  return { n, name, title, hidden, left, ratio, written, drafts, questions };
}

/** Turns the body of GET api/documents/{id} into the document and its pages, or undefined when it isn't that shape. */
export function parseDocumentPages(body: unknown): DocumentPages | undefined {
  if (!isRecord(body)) return undefined;
  const document = parseDocument(body.document);
  const progress = parseProgress(body.progress);
  const pages = parseList(body.pages, parsePageSummary);
  return document === undefined || progress === undefined || pages === undefined ? undefined : { document, progress, pages };
}

/** Reads the document with id and its pages from the app. */
export function readDocument(id: number, signal: AbortSignal): Promise<Read<DocumentPages>> {
  return getJson(`api/documents/${String(id)}`, signal, parseDocumentPages);
}
