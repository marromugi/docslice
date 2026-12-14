import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox, ToArea } from "@/lib/documents/reply";

/** The areas at the very place was had, an area numbered n when it was linked to, as the app finds them when it sends
 * (areasAt in app/server/internal/server/links.go, where the rule is told): one when the page has it, none when it is gone
 * or was cut otherwise, more when nothing tells them apart. */
export function areasAt(areas: readonly Area[], was: ToArea, n: number): Area[] {
  const there = areas.filter(({ box }) => box?.every((side, i) => side === was.box[i]));
  const same = there.filter((area) => area.kind === was.kind);
  const own = same.find((area) => area.n === n);
  if (own !== undefined) return [own];
  return same.length > 0 ? same : there;
}

/** The area of areas box is linked to; undefined when it is linked to none, or to one that is gone. */
export function linkedArea(box: DrawnBox, areas: readonly Area[]): Area | undefined {
  const { to, toArea } = box;
  if (typeof to !== "number") return undefined;
  if (toArea === undefined) return areas.find((area) => area.n === to);
  const fit = areasAt(areas, toArea, to);
  return fit.length === 1 ? fit[0] : undefined;
}
