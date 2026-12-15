import type { Shown } from "@/lib/documents/draftItems";

/** A note can be put on the area, given with the box a note on it is put as: it is a flow that was read, whose note goes
 * on the flow, or it has a place on the page to put a box over. */
export function takesNote({ area, box }: Shown["areas"][number]): boolean {
  return area.flow || box !== null;
}
