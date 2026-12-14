import type { DrawnBox } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";

/** Whether two boxes have the place and the kind of one area. Areas can share a place, and the kind is what the CLI tells
 * them apart by. Which area a box is on, its kind changed or not, is boxAreas's to say. */
export function sameArea(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && samePlace(a.at, b.at);
}
