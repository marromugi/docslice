import type { Shown } from "@/lib/documents/draftItems";

/** A note can be put on the area: it is a flow that was read, whose note goes on the flow, or it has a place on the page
 * to put a box over. placed is the area with the box a note on it is put as. */
export function takesNote({ area, box }: Shown["areas"][number]): boolean {
  return area.flow || box !== null;
}
