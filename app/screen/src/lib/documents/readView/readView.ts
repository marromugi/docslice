import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { Comment, Question, Spot, View } from "./type";

function text(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}

function parseSpot(item: unknown): Spot | undefined {
  if (!isRecord(item)) return undefined;
  const { page, x, y, w, h } = item;
  if (!isWholeNumber(page, 1) || typeof x !== "number" || typeof y !== "number" || typeof w !== "number" || typeof h !== "number") return undefined;
  return { page, x, y, w, h };
}

function isResult(value: unknown): value is Comment["result"] {
  return value === "" || value === "done" || value === "kept" || value === "asked";
}

function parseComment(item: unknown): Comment | undefined {
  if (!isRecord(item)) return undefined;
  const { id, from, to, what, quote, nth, said, sent, reply, ask, result, answer, after } = item;
  const marks = parseList(item.marks, text);
  if (!isWholeNumber(id, 1) || !isWholeNumber(from, 0) || !isWholeNumber(to, 0) || !isWholeNumber(nth, 0) || !isWholeNumber(reply, 0) || !isWholeNumber(ask, 0) || !isWholeNumber(after, 0)) return undefined;
  if (typeof what !== "string" || typeof quote !== "string" || typeof said !== "string" || typeof answer !== "string" || typeof sent !== "boolean") return undefined;
  if (marks === undefined || !isResult(result)) return undefined;
  return { id, from, to, what, quote, nth, said, marks, sent, reply, ask, result, answer, after };
}

function parseQuestion(item: unknown): Question | undefined {
  if (!isRecord(item)) return undefined;
  const { id, from, to } = item;
  const marks = parseList(item.marks, text);
  const options = parseList(item.options, text);
  if (!isWholeNumber(id, 1) || !isWholeNumber(from, 0) || !isWholeNumber(to, 0) || typeof item.text !== "string" || marks === undefined || options === undefined) return undefined;
  return { id, from, to, marks, text: item.text, options };
}

function parseNote(item: unknown): View["notes"][number] | undefined {
  return isRecord(item) && isWholeNumber(item.line, 1) && typeof item.text === "string" ? { line: item.line, text: item.text } : undefined;
}

/** Turns the body of GET api/documents/{id}/pages/{n} into what was written of the page and said of it, or undefined
 * when it isn't that shape. */
export function parseView(body: unknown): View | undefined {
  if (!isRecord(body)) return undefined;
  const { view } = body;
  if (!isRecord(view) || typeof view.written !== "boolean" || typeof view.mark !== "string" || typeof view.body !== "string" || !isRecord(view.places)) return undefined;
  const notes = parseList(view.notes, parseNote);
  const spots = parseList(view.spots, (line) => parseList(line, parseSpot));
  const comments = parseList(view.comments, parseComment);
  const questions = parseList(view.questions, parseQuestion);
  const places = new Map<string, Spot>();
  for (const [mark, item] of Object.entries(view.places)) {
    const spot = parseSpot(item);
    if (spot === undefined) return undefined;
    places.set(mark, spot);
  }
  if (notes === undefined || spots === undefined || comments === undefined || questions === undefined) return undefined;
  return { written: view.written, mark: view.mark, body: view.body, notes, spots, places, comments, questions };
}

/** Reads what was written of page n of the document with id, and what was said of it. */
export function readView(id: number, n: number, signal: AbortSignal): Promise<Read<View>> {
  return getJson(`api/documents/${String(id)}/pages/${String(n)}`, signal, parseView);
}
