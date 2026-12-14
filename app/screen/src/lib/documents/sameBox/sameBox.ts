import type { DrawnBox } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";

/** Whether two boxes say the same: kind, place, note and link. */
export function sameBox(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && samePlace(a.at, b.at) && a.said === b.said && a.as === b.as && a.to === b.to;
}
