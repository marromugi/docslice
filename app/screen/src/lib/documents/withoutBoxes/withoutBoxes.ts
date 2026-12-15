import type { AreasReply } from "@/lib/documents/reply";

/** The page's areas reply without any of its boxes, what a person wrote of the whole page left in it; undefined when
 * that leaves nothing. */
export function withoutBoxes(reply: AreasReply): AreasReply | undefined {
  return reply.said === "" ? undefined : { on: "areas", page: reply.page, boxes: [], said: reply.said, ordered: false };
}
