import type { DrawnBox, ToArea } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";

function sameToArea(a: ToArea | undefined, b: ToArea | undefined): boolean {
  if (a === undefined || b === undefined) return a === b;
  return a.kind === b.kind && a.box.every((side, i) => side === b.box[i]);
}

/** Whether two boxes say the same: kind, place, note, layout and link. */
export function sameBox(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && samePlace(a.at, b.at) && a.said === b.said && a.reshape === b.reshape && a.as === b.as && a.to === b.to && sameToArea(a.toArea, b.toArea);
}
