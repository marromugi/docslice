import type { DrawnBox, ToArea } from "@/lib/documents/reply";

function sameToArea(a: ToArea | undefined, b: ToArea | undefined): boolean {
  if (a === undefined || b === undefined) return a === b;
  return a.kind === b.kind && a.box.every((side, i) => side === b.box[i]);
}

/** Whether two boxes say the same: kind, place, note and link. */
export function sameBox(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && a.at.every((side, i) => side === b.at[i]) && a.said === b.said && a.as === b.as && a.to === b.to && sameToArea(a.toArea, b.toArea);
}
