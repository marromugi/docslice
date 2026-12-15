import { type AreaPlace, areaOf } from "@/lib/documents/areaOf";
import type { DrawnBox } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";

/** The index of the box that holds the note on an area, where areaBox is the box a note on it is put as: the first of
 * the area's own kind, else the first on it whose kind was changed; -1 when none is on it. */
export function boxOnArea(boxes: readonly DrawnBox[], areas: readonly AreaPlace[], areaBox: DrawnBox): number {
  const own = boxes.findIndex((box) => sameArea(box, areaBox));
  if (own !== -1) return own;
  return boxes.findIndex((box) => {
    const on = areaOf(box, areas);
    return on !== null && sameArea(on.box, areaBox);
  });
}
