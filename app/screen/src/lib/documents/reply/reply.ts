import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { Reply, WordsBox } from "./type";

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

/** Turns a reply as the app keeps it into a Reply, or undefined when it isn't one of the shapes. */
export function parseReply(value: unknown): Reply | undefined {
  if (!isRecord(value) || !isWholeNumber(value.page, 1)) return undefined;
  const { page, id, said, what, answer, area, kind } = value;
  if (value.boxes !== undefined) {
    const boxes = parseList(value.boxes, parseBox);
    return boxes === undefined || typeof said !== "string" ? undefined : { on: "words", page, said, boxes };
  }
  if (typeof id !== "string") return undefined;
  if (typeof said === "string") {
    if (what !== undefined && typeof what !== "string") return undefined;
    return { on: "said", page, id, said, ...(what === undefined ? {} : { what }) };
  }
  if (typeof answer !== "string") return undefined;
  if (area !== undefined && !isWholeNumber(area, 1)) return undefined;
  if (kind !== undefined && typeof kind !== "string") return undefined;
  return { on: "answer", page, id, answer, ...(area === undefined ? {} : { area }), ...(kind === undefined ? {} : { kind }) };
}

/** The reply as the app takes it: the CLI's shape, without `on`. */
export function replyBody(reply: Reply): unknown {
  switch (reply.on) {
    case "answer":
      return {
        page: reply.page,
        id: reply.id,
        answer: reply.answer,
        ...(reply.area === undefined ? {} : { area: reply.area }),
        ...(reply.kind === undefined ? {} : { kind: reply.kind }),
      };
    case "said":
      return { page: reply.page, id: reply.id, said: reply.said, ...(reply.what === undefined ? {} : { what: reply.what }) };
    case "words":
      return { page: reply.page, said: reply.said, boxes: reply.boxes };
    default: {
      const unknown: never = reply;
      throw new Error(`no body for reply ${JSON.stringify(unknown)}`);
    }
  }
}

/** What the reply is on, as the app names it: the draft keeps one reply per target. */
export function targetOf(reply: Reply): string {
  switch (reply.on) {
    case "answer":
    case "said":
      return `p${String(reply.page)} doubt ${reply.id}`;
    case "words":
      return `p${String(reply.page)} words`;
    default: {
      const unknown: never = reply;
      throw new Error(`no target for reply ${JSON.stringify(unknown)}`);
    }
  }
}
