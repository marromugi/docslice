import { takenBackWords } from "@/lib/documents/allTakenBack";
import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { parseList } from "@/lib/documents/parseList";
import type { At, DrawnBox, Reply, ToArea } from "./type";

function fraction(value: unknown): value is number {
  return typeof value === "number" && value >= 0 && value <= 1;
}

function parseAt(value: unknown): At | undefined {
  if (!Array.isArray(value) || value.length !== 4) return undefined;
  const sides: unknown[] = value;
  const [left, top, width, height] = sides;
  return fraction(left) && fraction(top) && fraction(width) && fraction(height) ? [left, top, width, height] : undefined;
}

function parseToArea(value: unknown): ToArea | undefined {
  if (!isRecord(value) || typeof value.kind !== "string" || !Array.isArray(value.box) || value.box.length !== 4) return undefined;
  const sides: unknown[] = value.box;
  const [left, top, width, height] = sides;
  return typeof left === "number" && typeof top === "number" && typeof width === "number" && typeof height === "number"
    ? { kind: value.kind, box: [left, top, width, height] }
    : undefined;
}

function parseBox(value: unknown): DrawnBox | undefined {
  if (!isRecord(value)) return undefined;
  const { kind, said, reshape, as, to } = value;
  const at = parseAt(value.at);
  if (typeof kind !== "string" || typeof said !== "string" || at === undefined) return undefined;
  if (reshape !== undefined && typeof reshape !== "string") return undefined;
  const box: DrawnBox = { kind, at, said, ...(reshape === undefined || reshape === "" ? {} : { reshape }) };
  if (as === undefined && to === undefined) return box;
  if ((as !== "on" && as !== "refer") || (typeof to !== "string" && !isWholeNumber(to, 1))) return undefined;
  if (value.toArea === undefined) return { ...box, as, to };
  const toArea = parseToArea(value.toArea);
  return toArea === undefined ? undefined : { ...box, as, to, toArea };
}

/** Turns a reply as the app keeps it into a Reply, or undefined when it isn't one of the shapes. */
export function parseReply(value: unknown): Reply | undefined {
  if (!isRecord(value) || !isWholeNumber(value.page, 1)) return undefined;
  const { page } = value;
  if (value.boxes !== undefined) {
    const { boxes, said, ordered, takenBack } = value;
    if (takenBack !== undefined && typeof takenBack !== "boolean") return undefined;
    const parsed = parseList(boxes, parseBox);
    if (parsed === undefined || (said !== undefined && typeof said !== "string") || (ordered !== undefined && typeof ordered !== "boolean")) return undefined;
    // One from before the app kept takenBack is told by its words, which the screen wrote for it.
    const all = parsed.length === 0 && (takenBack ?? said === takenBackWords);
    return { on: "areas", page, boxes: parsed, said: said ?? "", ordered: ordered ?? false, ...(all ? { takenBack: true } : {}) };
  }
  if (value.flow !== undefined) {
    const { flow, said } = value;
    return isWholeNumber(flow, 1) && typeof said === "string" ? { on: "flow", page, flow, said } : undefined;
  }
  const { id, said, answer, area, kind } = value;
  if (typeof id !== "string") return undefined;
  if (typeof said === "string") return { on: "said", page, id, said };
  if (typeof answer !== "string") return undefined;
  if (area !== undefined && !isWholeNumber(area, 1)) return undefined;
  if (kind !== undefined && typeof kind !== "string") return undefined;
  return { on: "answer", page, id, answer, ...(area === undefined ? {} : { area }), ...(kind === undefined ? {} : { kind }) };
}

/** The reply as the app takes it: the CLI's shape, without `on` and without the members left at their defaults. */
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
      return { page: reply.page, id: reply.id, said: reply.said };
    case "flow":
      return { page: reply.page, flow: reply.flow, said: reply.said };
    case "areas":
      return {
        page: reply.page,
        boxes: reply.boxes,
        ...(reply.said === "" ? {} : { said: reply.said }),
        ...(reply.ordered ? { ordered: true } : {}),
        ...(reply.boxes.length === 0 ? { takenBack: reply.takenBack === true } : {}),
      };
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
    case "flow":
      return `p${String(reply.page)} flow ${String(reply.flow)}`;
    case "areas":
      return `p${String(reply.page)} areas`;
    default: {
      const unknown: never = reply;
      throw new Error(`no target for reply ${JSON.stringify(unknown)}`);
    }
  }
}
