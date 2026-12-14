import type { At } from "@/lib/documents/reply";
import type { Target } from "./type";

const holds = ([left, top, width, height]: At, x: number, y: number) => x >= left && x <= left + width && y >= top && y <= top + height;
const size = ({ at }: Target) => at[2] * at[3];

/** What a link dropped at x, y (fractions of the picture) goes to: the smallest box there, else the smallest area
 * there; null over neither. Boxes come first: one is drawn over the areas, so it is what is seen under the pointer. */
export function targetAt(x: number, y: number, boxes: readonly Target[], areas: readonly Target[]): Target | null {
  for (const candidates of [boxes, areas]) {
    const under = candidates.filter((c) => holds(c.at, x, y)).sort((a, b) => size(a) - size(b));
    if (under[0] !== undefined) return under[0];
  }
  return null;
}
