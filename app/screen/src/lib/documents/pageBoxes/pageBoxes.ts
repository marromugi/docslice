import { boxAreas } from "@/lib/documents/boxAreas";
import { boxLetter } from "@/lib/documents/boxLetter";
import type { Shown } from "@/lib/documents/draftItems";
import type { Reply } from "@/lib/documents/reply";
import type { PageBox } from "./type";

/** The boxes of the shown page's areas reply, each with its letter and the area it is on; a box on no area is one a person
 * drew. */
export function pageBoxes(reply: Extract<Reply, { on: "areas" }> | undefined, shown: Shown): PageBox[] {
  if (reply === undefined || reply.page !== shown.page) return [];
  const on = boxAreas(reply.boxes, shown.areas);
  return reply.boxes.map((box, index) => ({
    index,
    letter: boxLetter(index),
    box,
    area: on[index]?.area ?? null,
  }));
}
