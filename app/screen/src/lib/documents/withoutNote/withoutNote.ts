import type { Reply } from "@/lib/documents/reply";

/** The areas reply without its box at index, or without what it said of the whole page when index is "page"; null
 * when nothing is left, so the reply comes out of the draft. Reading in the boxes' order needs two boxes or more. */
export function withoutNote(reply: Extract<Reply, { on: "areas" }>, index: number | "page"): Extract<Reply, { on: "areas" }> | null {
  const boxes = index === "page" ? reply.boxes : reply.boxes.filter((_, i) => i !== index);
  const said = index === "page" ? "" : reply.said;
  if (boxes.length === 0 && said === "") return null;
  return { ...reply, boxes, said, ordered: reply.ordered && boxes.length >= 2 };
}
