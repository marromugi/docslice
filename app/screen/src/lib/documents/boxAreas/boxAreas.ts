import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";
import { samePlace } from "@/lib/documents/samePlace";
import type { AreaPlace } from "./type";

/** The area each of a page's boxes is on, in the boxes' order; null for a box on none, which a person drew. A box is
 * on an area at its very place, whatever kind it says the area should be. Areas can share a place, so a box of an
 * area's own kind is on that area, and the boxes of other kinds then take the areas there no box is on yet, the first
 * box the first area. Areas alike in place and kind can't be told apart, here or by the CLI: a box on one is on all of
 * them, and the first is given. */
export function boxAreas(boxes: readonly DrawnBox[], areas: Shown["areas"]): (AreaPlace | null)[] {
  const places = areas.flatMap(({ area, box }) => (box === null ? [] : [{ area, box }]));
  const on: (AreaPlace | null)[] = boxes.map((box) => places.find((place) => sameArea(place.box, box)) ?? null);
  const free = (place: AreaPlace) => !on.some((taken) => taken !== null && sameArea(taken.box, place.box));
  boxes.forEach((box, i) => {
    on[i] ??= places.find((place) => samePlace(place.box.at, box.at) && free(place)) ?? null;
  });
  return on;
}
