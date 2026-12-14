import type { DrawnBox } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";

/** Whether two boxes stand for the same area: the same kind at the same place. Areas can share a box, and the kind is
 * what the CLI tells them apart by. */
export function sameArea(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && samePlace(a.at, b.at);
}
