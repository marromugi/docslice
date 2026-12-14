import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** What a box is called wherever the screen names it as something: "Area 2 as title" for one that gives the area it is on
 * another kind, as the picture shows that area and not the box; else by its letter, "Box A". The area comes first, so a
 * name cut at its end still says which. */
export function boxName(letter: string, box: DrawnBox, area: Area | null): string {
  return area === null || area.kind === box.kind ? `Box ${letter}` : `Area ${String(area.n)} as ${box.kind}`;
}
