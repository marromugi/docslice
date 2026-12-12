import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseDocument } from "@/lib/documents/parseDocument";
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
  if (!isRecord(body) || !Array.isArray(body.pages)) return undefined;
  const document = parseDocument(body.document);
  if (document === undefined) return undefined;
  const pages: PageSummary[] = [];
  for (const item of body.pages) {
    const page = parsePageSummary(item);
    if (page === undefined) return undefined;
    pages.push(page);
  }
  return { document, pages };
}

/** Reads the document with id and its pages from the app. */
export function readDocument(id: number, signal: AbortSignal): Promise<Read<DocumentPages>> {
  return getJson(`api/documents/${String(id)}`, signal, parseDocumentPages);
}
