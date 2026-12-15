import type { DrawnBox } from "@/lib/documents/reply";
import { samePlace } from "@/lib/documents/samePlace";
import type { AreaPlace, PlacedArea } from "./type";

/** The area a box is on: the one at its very place, whatever kind the box says it should be. Where areas share that
 * place, the one of the box's kind; a box of none of their kinds is on none of them, as nothing says which it is for and
 * a guess would let a note on one area replace the words written for another. Areas alike in place and kind can't be told
 * apart, and the first is given. null for a box on no area. */
export function areaOf(box: DrawnBox, areas: readonly AreaPlace[]): PlacedArea | null {
  const there = areas.flatMap((a) => (a.box !== null && samePlace(a.box.at, box.at) ? [{ area: a.area, box: a.box }] : []));
  const own = there.find((a) => a.box.kind === box.kind);
  if (own !== undefined) return own;
  const first = there[0];
  return first !== undefined && there.every((a) => a.box.kind === first.box.kind) ? first : null;
}
