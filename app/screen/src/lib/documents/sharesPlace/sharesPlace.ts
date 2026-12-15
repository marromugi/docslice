import { noteBox } from "@/lib/documents/noteBox";
import type { Area } from "@/lib/documents/readPage";
import { samePlace } from "@/lib/documents/samePlace";

/** Whether another of the page's areas is at the very place a box over area is put, as areaOf compares them: a box
 * there can then be read as on that other area, or on none. size is the page's, in the units of each area's box. */
export function sharesPlace(area: Area, areas: readonly Area[], size: [width: number, height: number]): boolean {
  const own = noteBox(area, size, "");
  if (own === null) return false;
  return areas.some((other) => {
    const there = other.n === area.n ? null : noteBox(other, size, "");
    return there !== null && samePlace(there.at, own.at);
  });
}
