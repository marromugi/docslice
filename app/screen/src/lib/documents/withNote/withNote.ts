import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** Whether two boxes sit at the same place. */
export function samePlace(a: DrawnBox, b: DrawnBox): boolean {
  return a.at.every((side, i) => side === b.at[i]);
}

/** The page's areas reply with box in it: in place of a box at the same place, else after the others. The CLI keeps one
 * areas reply per page, so every note on the page's areas goes in one. */
export function withNote(current: Extract<Reply, { on: "areas" }> | undefined, page: number, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (current === undefined) return { on: "areas", page, boxes: [box], said: "", ordered: false };
  const at = current.boxes.findIndex((b) => samePlace(b, box));
  const boxes = at === -1 ? [...current.boxes, box] : current.boxes.map((b, i) => (i === at ? { ...b, said: box.said } : b));
  return { ...current, boxes };
}
