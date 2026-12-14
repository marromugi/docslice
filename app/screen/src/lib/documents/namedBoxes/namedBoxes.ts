import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** A page's boxes, each with what it is called wherever the screen names it: "Area 2 as title" for one that gives the area
 * it is on another kind, as the picture shows that area and not the box, with its letter after it when another box there
 * gives it the same kind; else its letter, "Box A". The area comes first, so a name cut at its end still says which. */
export function namedBoxes<T extends { letter: string; box: DrawnBox; area: Area | null }>(boxes: readonly T[]): (T & { name: string })[] {
  return boxes.map((one) => {
    const { letter, box, area } = one;
    if (area === null || area.kind === box.kind) return { ...one, name: `Box ${letter}` };
    const name = `Area ${String(area.n)} as ${box.kind}`;
    const alike = boxes.filter((other) => other.area?.n === area.n && other.box.kind === box.kind);
    return { ...one, name: alike.length > 1 ? `${name} (Box ${letter})` : name };
  });
}
