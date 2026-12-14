import type { Area, Box } from "@/lib/documents/readPage";
import type { DrawnBox, ToArea } from "@/lib/documents/reply";

/** The part two places share of all they cover, from 0 to 1; 1 for the same place, one with no width or height too. */
function shared(a: Box, b: Box): number {
  if (a.every((side, i) => side === b[i])) return 1;
  const width = Math.min(a[0] + a[2], b[0] + b[2]) - Math.max(a[0], b[0]);
  const height = Math.min(a[1] + a[3], b[1] + b[3]) - Math.max(a[1], b[1]);
  if (width <= 0 || height <= 0) return 0;
  const both = width * height;
  return both / (a[2] * a[3] + b[2] * b[3] - both);
}

/** The areas that fit was, an area numbered n when it was linked to, best, as the app finds them when it sends
 * (areasAt in app/server/internal/server/links.go, where the rule is told): one where the page has what was linked to,
 * none when that is gone, more when nothing tells them apart. */
export function areasAt(areas: readonly Area[], was: ToArea, n: number): Area[] {
  let fit: Area[] = [];
  let best: readonly number[] = [0, 0, 0];
  for (const area of areas) {
    if (area.box === null) continue;
    const share = shared(area.box, was.box);
    if (share <= 0.5) continue;
    const by = [share, area.kind === was.kind ? 1 : 0, share === 1 && area.n === n ? 1 : 0];
    const better = by.map((v, i) => v - (best[i] ?? 0)).find((v) => v !== 0) ?? 0;
    if (better > 0) [fit, best] = [[area], by];
    else if (better === 0) fit.push(area);
  }
  return fit;
}

/** The area of areas box is linked to; undefined when it is linked to none, or to one that is gone. */
export function linkedArea(box: DrawnBox, areas: readonly Area[]): Area | undefined {
  const { to, toArea } = box;
  if (typeof to !== "number") return undefined;
  if (toArea === undefined) return areas.find((area) => area.n === to);
  const fit = areasAt(areas, toArea, to);
  return fit.length === 1 ? fit[0] : undefined;
}
