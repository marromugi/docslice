import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { writeJson, type Written } from "@/lib/documents/writeJson";
import type { Handoff, PaneState } from "./type";

const states: Record<PaneState, true> = {
  off: true,
  away: true,
  none: true,
  queued: true,
  starting: true,
  working: true,
  blocked: true,
  idle: true,
  unknown: true,
  ended: true,
  lost: true,
};

function isPaneState(value: unknown): value is PaneState {
  return typeof value === "string" && Object.hasOwn(states, value);
}

/** Turns the body of GET api/documents/{id}/handoff, or of a tidying's, into where it stands with herdr, or undefined. */
export function parseHandoff(body: unknown): Handoff | undefined {
  if (!isRecord(body)) return undefined;
  const { state, note, left, again } = body;
  if (!isPaneState(state) || typeof note !== "string" || typeof left !== "boolean" || typeof again !== "boolean") return undefined;
  return { state, note, left, again };
}

/** What a pane works on: a document, or a tidying of several. */
export type Handed = "documents" | "tidies";

/** Reads where the document with id stands with herdr. */
export function readHandoff(id: number, signal: AbortSignal): Promise<Read<Handoff>> {
  return getJson(`api/documents/${String(id)}/handoff`, signal, parseHandoff);
}

/** Reads where the tidying with id stands with herdr, and the line that carries it on in a Claude Code of the person's. */
export function readTidyHandoff(id: number, signal: AbortSignal): Promise<Read<Handoff & { command: string }>> {
  return getJson(`api/tidies/${String(id)}/handoff`, signal, (body) => {
    const handoff = parseHandoff(body);
    return handoff !== undefined && isRecord(body) && typeof body.command === "string" ? { ...handoff, command: body.command } : undefined;
  });
}

/** Has the app queue the work of the document or the tidying with id for herdr once more. */
export function handAgain(of: Handed, id: number): Promise<Written<true>> {
  return writeJson(`api/${of}/${String(id)}/handoff`, "POST", undefined, (body) => (isRecord(body) && body.queued === true ? true : undefined));
}
