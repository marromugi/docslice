import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { Reply, WordsBox, WordsLines } from "./type";

function fraction(value: unknown): value is number {
  return typeof value === "number" && value >= 0 && value <= 1;
}

/** A box kept without a comment has none written. */
function parseBox(value: unknown): WordsBox | undefined {
  if (!isRecord(value) || !Array.isArray(value.at) || value.at.length !== 4) return undefined;
  const sides: unknown[] = value.at;
  const [left, top, width, height] = sides;
  const said = value.said ?? "";
  if (typeof said !== "string") return undefined;
  return fraction(left) && fraction(top) && fraction(width) && fraction(height) ? { at: [left, top, width, height], said } : undefined;
}

function parseLines(value: unknown): WordsLines | undefined {
  if (!isRecord(value)) return undefined;
  const { from, to, text, said } = value;
  if (!isWholeNumber(from, 1) || !isWholeNumber(to, from) || typeof text !== "string" || typeof said !== "string") return undefined;
  return { from, to, text, said };
}

/** Turns a reply as the app keeps it into a Reply, or undefined when it isn't that shape. */
export function parseReply(value: unknown): Reply | undefined {
  if (!isRecord(value) || !isWholeNumber(value.page, 1) || typeof value.said !== "string") return undefined;
  const lines = parseList(value.lines ?? [], parseLines);
  const boxes = parseList(value.boxes, parseBox);
  return lines === undefined || boxes === undefined ? undefined : { page: value.page, said: value.said, lines, boxes };
}
