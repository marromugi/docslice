import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { Area, Box, Doubt, DoubtOption, Lines, MissingText, Page, PageMarkdown, TextCheck } from "./type";

function finite(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

function text(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}

function parseBox(value: unknown): Box | null | undefined {
  if (value === null) return null;
  if (!Array.isArray(value) || value.length !== 4) return undefined;
  const sides: unknown[] = value;
  const [x, y, width, height] = sides;
  return finite(x) && finite(y) && finite(width) && finite(height) ? [x, y, width, height] : undefined;
}

function parseLines(value: unknown): Lines | null | undefined {
  if (value === null) return null;
  if (!Array.isArray(value) || value.length !== 2) return undefined;
  const ends: unknown[] = value;
  const [first, last] = ends;
  return isWholeNumber(first, 1) && isWholeNumber(last, first) ? [first, last] : undefined;
}

function parseArea(item: unknown): Area | undefined {
  if (!isRecord(item)) return undefined;
  const { n, kind, label, flow, omitted } = item;
  const box = parseBox(item.box);
  const pageMdLines = parseLines(item.pageMdLines);
  if (!isWholeNumber(n, 1) || typeof kind !== "string" || typeof label !== "string" || typeof flow !== "boolean" || typeof omitted !== "boolean" || box === undefined || pageMdLines === undefined) return undefined;
  return { n, kind, label, box, pageMdLines, flow, omitted };
}

function parseOption(item: unknown): DoubtOption | undefined {
  if (!isRecord(item) || typeof item.says !== "string" || typeof item.value !== "string") return undefined;
  return { says: item.says, value: item.value };
}

function parseDoubt(item: unknown): Doubt | undefined {
  if (!isRecord(item)) return undefined;
  const { id, what, within, write, note } = item;
  const areas = parseList(item.areas, (area) => (isWholeNumber(area, 1) ? area : undefined));
  const choices = parseList(item.choices, text);
  const options = item.options === null ? null : parseList(item.options, parseOption);
  if (typeof id !== "string" || typeof what !== "string" || areas === undefined || choices === undefined || options === undefined) return undefined;
  if (within !== null && !isWholeNumber(within, 1)) return undefined;
  if (write !== null && typeof write !== "string") return undefined;
  if (note !== null && typeof note !== "string") return undefined;
  return { id, what, areas, within, options, write, choices, note };
}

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
  const { n, built, chartOnly, picture, linesKept, markdown, markdownMark, handEdited } = body;
  if (!isWholeNumber(n, 1) || typeof built !== "boolean" || typeof chartOnly !== "boolean" || typeof picture !== "boolean" || typeof linesKept !== "boolean") {
    return undefined;
  }
  if (markdown !== null && typeof markdown !== "string") return undefined;
  if (markdownMark !== null && typeof markdownMark !== "string") return undefined;
  if (typeof handEdited !== "boolean") return undefined;
  const textCheck = parseTextCheck(body.textCheck);
  if (textCheck === undefined) return undefined;
  const pageMd: PageMarkdown = { markdown, markdownMark, handEdited, textCheck };
  if (!built) return { state: "unbuilt", n, ...pageMd };
  const doubts = parseList(body.doubts, parseDoubt);
  if (doubts === undefined) return undefined;
  if (chartOnly) return { state: "chartOnly", n, doubts, ...pageMd };
  const size = parseList(body.size, (side) => (finite(side) && side > 0 ? side : undefined));
  const areas = parseList(body.areas, parseArea);
  const [width, height] = size ?? [];
  if (size?.length !== 2 || width === undefined || height === undefined || areas === undefined) return undefined;
  return { state: "built", n, picture, linesKept, size: [width, height], areas, doubts, ...pageMd };
}

/** Reads page n of the document with id from the app. */
export function readPage(id: number, n: number, signal: AbortSignal): Promise<Read<Page>> {
  return getJson(`api/documents/${String(id)}/pages/${String(n)}`, signal, parsePage);
}
