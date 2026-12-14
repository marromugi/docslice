import type { AreasReply } from "@/lib/documents/reply";

/** For whoever takes the send in; the agent reads it as what the person wrote of the page. */
const said = "前に送ったこのページの領域への指摘は、すべて取り消す";

/** The areas reply that clears what was sent of the page before. The CLI refuses one with neither a box nor words; words
 * alone leave the page with no box. */
export function allTakenBack(page: number): AreasReply {
  return { on: "areas", page, boxes: [], said, ordered: false };
}

/** Whether the reply is one allTakenBack made: nothing in it is still wanted on the page. */
export function isAllTakenBack(reply: AreasReply): boolean {
  return reply.boxes.length === 0 && reply.said === said;
}
