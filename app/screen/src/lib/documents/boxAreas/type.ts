import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** An area with a place on the page, and the box a note on it is put as. */
export type AreaPlace = { area: Area; box: DrawnBox };
