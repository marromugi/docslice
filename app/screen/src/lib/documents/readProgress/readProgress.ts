import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import type { Progress } from "./type";

const states: readonly unknown[] = ["none", "older", "writing", "written"] satisfies Progress["state"][];

function isState(value: unknown): value is Progress["state"] {
  return states.includes(value);
}

/** Turns a document's progress as the app sends it into a Progress, or undefined when it isn't that shape. */
export function parseProgress(body: unknown): Progress | undefined {
  if (!isRecord(body)) return undefined;
  const { state, pages, written, drafts, waiting, questions, handed } = body;
  if (!isState(state) || !isWholeNumber(pages, 0) || !isWholeNumber(written, 0)) return undefined;
  if (!isWholeNumber(drafts, 0) || !isWholeNumber(waiting, 0) || !isWholeNumber(questions, 0) || typeof handed !== "boolean") return undefined;
  return { state, pages, written, drafts, waiting, questions, handed };
}

/** Reads where the document with id stands from the app. */
export function readProgress(id: number, signal: AbortSignal): Promise<Read<Progress>> {
  return getJson(`api/documents/${String(id)}/progress`, signal, parseProgress);
}
