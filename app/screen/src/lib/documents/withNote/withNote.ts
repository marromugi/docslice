import { boxAreas } from "@/lib/documents/boxAreas";
import { boxOnArea } from "@/lib/documents/boxOnArea";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** The shown page's areas reply with the note box, which is placed as its area is: on the box already on that area,
 * which keeps its kind and link, else after the others. The CLI keeps one areas reply per page, so every note on the
 * page's areas goes in one. */
export function withNote(current: Extract<Reply, { on: "areas" }> | undefined, { page, areas }: Shown, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (current === undefined) return { on: "areas", page, boxes: [box], said: "", ordered: false };
  const at = boxOnArea(boxAreas(current.boxes, areas), box);
  const boxes = at === -1 ? [...current.boxes, box] : current.boxes.map((b, i) => (i === at ? { ...b, said: box.said } : b));
  return { ...current, boxes };
}
