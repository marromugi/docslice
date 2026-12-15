import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** An area and the box a note on it is put as; null when no box can be put on it. */
export type AreaPlace = { area: Area; box: DrawnBox | null };

/** An area a box can be put on, and that box. */
export type PlacedArea = { area: Area; box: DrawnBox };
