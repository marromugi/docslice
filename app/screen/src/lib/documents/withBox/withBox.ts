import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** The areas reply with its box at index put in place of the one there, so no letter changes and every relation to
 * it still holds. An index past its boxes changes nothing. */
export function withBox(reply: Extract<Reply, { on: "areas" }>, index: number, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (index < 0 || index >= reply.boxes.length) return reply;
  return { ...reply, boxes: reply.boxes.map((b, i) => (i === index ? box : b)) };
}
