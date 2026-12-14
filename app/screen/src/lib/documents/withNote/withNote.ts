import type { DrawnBox, Reply } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";

/** The page's areas reply with box in it: in place of the box for the same area, else after the others. The CLI keeps one
 * areas reply per page, so every note on the page's areas goes in one. */
export function withNote(current: Extract<Reply, { on: "areas" }> | undefined, page: number, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (current === undefined) return { on: "areas", page, boxes: [box], said: "", ordered: false };
  const at = current.boxes.findIndex((b) => sameArea(b, box));
  const boxes = at === -1 ? [...current.boxes, box] : current.boxes.map((b, i) => (i === at ? { ...b, said: box.said } : b));
  return { ...current, boxes };
}
