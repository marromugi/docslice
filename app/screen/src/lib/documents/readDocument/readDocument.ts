import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseDocument } from "@/lib/documents/parseDocument";
import { parseList } from "@/lib/documents/parseList";
import type { DocumentPages, PageSummary } from "./type";

function parsePageSummary(item: unknown): PageSummary | undefined {
  if (!isRecord(item)) return undefined;
  const { n, name, hidden, chartOnly, built, unreadable, doubts } = item;
  if (!isWholeNumber(n, 1) || typeof hidden !== "boolean" || typeof chartOnly !== "boolean" || typeof built !== "boolean" || typeof unreadable !== "boolean") {
    return undefined;
  }
  if (name !== null && typeof name !== "string") return undefined;
  if (doubts !== null && !isWholeNumber(doubts, 0)) return undefined;
  return { n, name, hidden, chartOnly, built, unreadable, doubts };
}

/** Turns the body of GET api/documents/{id} into the document and its pages, or undefined when it isn't that shape. */
export function parseDocumentPages(body: unknown): DocumentPages | undefined {
  if (!isRecord(body)) return undefined;
  const document = parseDocument(body.document);
  const pages = parseList(body.pages, parsePageSummary);
  return document === undefined || pages === undefined ? undefined : { document, pages };
}

/** Reads the document with id and its pages from the app. */
export function readDocument(id: number, signal: AbortSignal): Promise<Read<DocumentPages>> {
  return getJson(`api/documents/${String(id)}`, signal, parseDocumentPages);
}
