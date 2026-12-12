import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import type { Area, Box, Doubt, DoubtOption, Lines, Page } from "./type";

function finite(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

/** Reads value as a list whose every item parse turns into a T, or undefined when it is anything else. */
function list<T>(value: unknown, parse: (item: unknown) => T | undefined): T[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const items: T[] = [];
  for (const item of value) {
    const parsed = parse(item);
    if (parsed === undefined) return undefined;
    items.push(parsed);
  }
  return items;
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
  const { n, kind, label } = item;
  const box = parseBox(item.box);
  const pageMdLines = parseLines(item.pageMdLines);
  if (!isWholeNumber(n, 1) || typeof kind !== "string" || typeof label !== "string" || box === undefined || pageMdLines === undefined) return undefined;
  return { n, kind, label, box, pageMdLines };
}

function parseOption(item: unknown): DoubtOption | undefined {
  if (!isRecord(item) || typeof item.says !== "string" || typeof item.value !== "string") return undefined;
  return { says: item.says, value: item.value };
}

function parseDoubt(item: unknown): Doubt | undefined {
  if (!isRecord(item)) return undefined;
  const { id, what, within, write, note } = item;
  const areas = list(item.areas, (area) => (isWholeNumber(area, 1) ? area : undefined));
  const choices = list(item.choices, text);
  const options = item.options === null ? null : list(item.options, parseOption);
  if (typeof id !== "string" || typeof what !== "string" || areas === undefined || choices === undefined || options === undefined) return undefined;
  if (within !== null && !isWholeNumber(within, 1)) return undefined;
  if (write !== null && typeof write !== "string") return undefined;
  if (note !== null && typeof note !== "string") return undefined;
  return { id, what, areas, within, options, write, choices, note };
}

/** Turns the body of GET api/documents/{id}/pages/{n} into a Page, or undefined when it isn't that shape. */
export function parsePage(body: unknown): Page | undefined {
  if (!isRecord(body)) return undefined;
  const { n, built, chartOnly, picture, linesKept, markdown } = body;
  if (!isWholeNumber(n, 1) || typeof built !== "boolean" || typeof chartOnly !== "boolean" || typeof picture !== "boolean" || typeof linesKept !== "boolean") {
    return undefined;
  }
  if (markdown !== null && typeof markdown !== "string") return undefined;
  if (!built) return { state: "unbuilt", n, markdown };
  const doubts = list(body.doubts, parseDoubt);
  if (doubts === undefined) return undefined;
  if (chartOnly) return { state: "chartOnly", n, doubts, markdown };
  const size = list(body.size, (side) => (finite(side) && side > 0 ? side : undefined));
  const areas = list(body.areas, parseArea);
  const [width, height] = size ?? [];
  if (size?.length !== 2 || width === undefined || height === undefined || areas === undefined) return undefined;
  return { state: "built", n, picture, linesKept, size: [width, height], areas, doubts, markdown };
}

/** Reads page n of the document with id from the app. */
export function readPage(id: number, n: number, signal: AbortSignal): Promise<Read<Page>> {
  return getJson(`api/documents/${String(id)}/pages/${String(n)}`, signal, parsePage);
}
