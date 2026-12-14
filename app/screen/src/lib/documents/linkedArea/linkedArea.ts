import type { Area, Box } from "@/lib/documents/readPage";
import type { DrawnBox, ToArea } from "@/lib/documents/reply";

/** Whether two places share more than half of all they cover. */
function shareHalf(a: Box, b: Box): boolean {
  const width = Math.min(a[0] + a[2], b[0] + b[2]) - Math.max(a[0], b[0]);
  const height = Math.min(a[1] + a[3], b[1] + b[3]) - Math.max(a[1], b[1]);
  if (width <= 0 || height <= 0) return false;
  const both = width * height;
  return both > (a[2] * a[3] + b[2] * b[3] - both) / 2;
}

/** The areas that may be was, an area numbered n when it was linked to, as the app finds them when it sends (areasAt in
 * app/server/internal/server/links.go, where the rule is told): one when the page has it, none when it is gone, more when
 * nothing tells them apart. */
export function areasAt(areas: readonly Area[], was: ToArea, n: number): Area[] {
  const same: Area[] = [];
  const may: Area[] = [];
  for (const area of areas) {
    const { box } = area;
    if (box === null) continue;
    const there = box.every((side, i) => side === was.box[i]);
    const kind = area.kind === was.kind;
    if (there && kind) {
      if (area.n === n) return [area];
      same.push(area);
    }
    if (there || (kind && shareHalf(box, was.box))) may.push(area);
  }
  return same.length > 0 ? same : may;
}

/** The area of areas box is linked to; undefined when it is linked to none, or to one that is gone. */
export function linkedArea(box: DrawnBox, areas: readonly Area[]): Area | undefined {
  const { to, toArea } = box;
  if (typeof to !== "number") return undefined;
  if (toArea === undefined) return areas.find((area) => area.n === to);
  const fit = areasAt(areas, toArea, to);
  return fit.length === 1 ? fit[0] : undefined;
}
