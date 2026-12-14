import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** The areas reply with its box at index put in place of the one there, so no letter changes and every link to it
 * still holds. An index the reply has no box at is a bug in the caller. */
export function withBox(reply: Extract<Reply, { on: "areas" }>, index: number, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (!Number.isInteger(index) || index < 0 || index >= reply.boxes.length) throw new Error(`the areas reply of page ${String(reply.page)} has no box ${String(index)}`);
  return { ...reply, boxes: reply.boxes.map((b, i) => (i === index ? box : b)) };
}
