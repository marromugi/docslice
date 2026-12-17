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

/** Turns the body of GET api/documents/{id}/handoff into where the document stands with herdr, or undefined. */
export function parseHandoff(body: unknown): Handoff | undefined {
  if (!isRecord(body)) return undefined;
  const { state, note, left, again } = body;
  if (!isPaneState(state) || typeof note !== "string" || typeof left !== "boolean" || typeof again !== "boolean") return undefined;
  return { state, note, left, again };
}

/** Reads where the document with id stands with herdr. */
export function readHandoff(id: number, signal: AbortSignal): Promise<Read<Handoff>> {
  return getJson(`api/documents/${String(id)}/handoff`, signal, parseHandoff);
}

/** Has the app queue the work of the document with id for herdr once more. */
export function handAgain(id: number): Promise<Written<true>> {
  return writeJson(`api/documents/${String(id)}/handoff`, "POST", undefined, (body) => (isRecord(body) && body.queued === true ? true : undefined));
}
