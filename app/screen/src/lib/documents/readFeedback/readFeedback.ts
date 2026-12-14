import { getJson, type Read } from "@/lib/documents/getJson";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseReply } from "@/lib/documents/reply";
import type { Feedback, KeptReply, Send } from "./type";

/** Turns a send as the app answers it into a Send, or undefined when it isn't that shape. */
export function parseSend(value: unknown): Send | undefined {
  if (!isRecord(value)) return undefined;
  const { n, at, file, line } = value;
  return isWholeNumber(n, 1) && typeof at === "string" && typeof file === "string" && typeof line === "string" ? { n, at, file, line } : undefined;
}

/** Turns a reply as the app answers it into a KeptReply, or undefined when it isn't that shape. */
export function parseKeptReply(value: unknown): KeptReply | undefined {
  if (!isRecord(value)) return undefined;
  const { id, target, updatedAt, sent } = value;
  const reply = parseReply(value.reply);
  if (!isWholeNumber(id, 1) || typeof target !== "string" || typeof updatedAt !== "string" || reply === undefined) return undefined;
  if (sent === null) return { id, target, reply, updatedAt, sent: null };
  if (!isRecord(sent) || !isWholeNumber(sent.n, 1) || typeof sent.at !== "string") return undefined;
  return { id, target, reply, updatedAt, sent: { n: sent.n, at: sent.at } };
}

/** Reads every item of value with parse, or undefined when value isn't a list or an item isn't that shape. */
export function parseList<T>(value: unknown, parse: (item: unknown) => T | undefined): T[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const items: T[] = [];
  for (const item of value) {
    const parsed = parse(item);
    if (parsed === undefined) return undefined;
    items.push(parsed);
  }
  return items;
}

function parseFeedback(body: unknown): Feedback | undefined {
  if (!isRecord(body)) return undefined;
  const replies = parseList(body.replies, parseKeptReply);
  const sends = parseList(body.sends, parseSend);
  return replies === undefined || sends === undefined ? undefined : { replies, sends };
}

/** Reads the replies the app keeps for the document with id, the draft's and the sent ones, and its sends. */
export function readFeedback(id: number, signal: AbortSignal): Promise<Read<Feedback>> {
  return getJson(`api/documents/${String(id)}/feedback`, signal, parseFeedback);
}
