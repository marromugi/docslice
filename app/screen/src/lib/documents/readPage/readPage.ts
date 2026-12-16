import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { MissingText, Page, PageMarkdown, TextCheck } from "./type";

function parseMissing(item: unknown): MissingText | undefined {
  if (!isRecord(item)) return undefined;
  const { text, now, built } = item;
  return typeof text === "string" && isWholeNumber(now, 0) && isWholeNumber(built, 1) ? { text, now, built } : undefined;
}

function parseTextCheck(value: unknown): TextCheck | null | undefined {
  if (value === null) return null;
  if (!isRecord(value) || typeof value.current !== "boolean") return undefined;
  const missing = parseList(value.missing, parseMissing);
  return missing === undefined ? undefined : { missing, current: value.current };
}

/** Turns the body of GET api/documents/{id}/pages/{n} into a Page, or undefined when it isn't that shape. */
export function parsePage(body: unknown): Page | undefined {
  if (!isRecord(body)) return undefined;
  const { n, built, chartOnly, picture, markdown, markdownMark, handEdited } = body;
  if (!isWholeNumber(n, 1) || typeof built !== "boolean" || typeof chartOnly !== "boolean" || typeof picture !== "boolean") {
    return undefined;
  }
  if (markdown !== null && typeof markdown !== "string") return undefined;
  if (markdownMark !== null && typeof markdownMark !== "string") return undefined;
  if (typeof handEdited !== "boolean") return undefined;
  const textCheck = parseTextCheck(body.textCheck);
  if (textCheck === undefined) return undefined;
  const pageMd: PageMarkdown = { markdown, markdownMark, handEdited, textCheck };
  if (!built) return { state: "unbuilt", n, ...pageMd };
  return chartOnly ? { state: "chartOnly", n, ...pageMd } : { state: "built", n, picture, ...pageMd };
}

/** Reads page n of the document with id from the app. */
export function readPage(id: number, n: number, signal: AbortSignal): Promise<Read<Page>> {
  return getJson(`api/documents/${String(id)}/pages/${String(n)}`, signal, parsePage);
}
