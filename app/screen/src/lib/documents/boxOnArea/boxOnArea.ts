import type { AreaPlace } from "@/lib/documents/boxAreas";
import type { DrawnBox } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";

/** The index of the first box on the area a note is put on as areaBox, where on is the area each box is on (boxAreas);
 * -1 when no box is. */
export function boxOnArea(on: readonly (AreaPlace | null)[], areaBox: DrawnBox): number {
  return on.findIndex((place) => place !== null && sameArea(place.box, areaBox));
}
