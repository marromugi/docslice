import type { DrawnBox } from "@/lib/documents/reply";

/** Whether two boxes say the same: kind, place, note and link. */
export function sameBox(a: DrawnBox, b: DrawnBox): boolean {
  return a.kind === b.kind && a.at.every((side, i) => side === b.at[i]) && a.said === b.said && a.as === b.as && a.to === b.to;
}
