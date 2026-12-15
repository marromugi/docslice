import { boxLetter } from "@/lib/documents/boxLetter";
import { relinked } from "@/lib/documents/relinked";
import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** box as it reads once the box at index is gone: the boxes after it move up a letter, so a box it points at by
 * letter is named by its new one, and a box that pointed at the one gone points at nothing. */
function relettered(box: DrawnBox, index: number, boxes: readonly DrawnBox[]): DrawnBox {
  if (typeof box.to !== "string") return box;
  const named = box.to;
  const to = boxes.findIndex((_, i) => boxLetter(i) === named);
  if (to === index) return relinked(box, null);
  return to > index ? { ...box, to: boxLetter(to - 1) } : box;
}

/** The areas reply without its box at index, or without what it said of the whole page when index is "page"; null
 * when nothing is left, so the reply comes out of the draft. Reading in the boxes' order needs two boxes or more. */
export function withoutNote(reply: Extract<Reply, { on: "areas" }>, index: number | "page"): Extract<Reply, { on: "areas" }> | null {
  const boxes = index === "page" ? reply.boxes : reply.boxes.filter((_, i) => i !== index).map((box) => relettered(box, index, reply.boxes));
  const said = index === "page" ? "" : reply.said;
  if (boxes.length === 0 && said === "") return null;
  return { ...reply, boxes, said, ordered: reply.ordered && boxes.length >= 2 };
}
