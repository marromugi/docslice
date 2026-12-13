import { boxLetter } from "@/lib/documents/boxLetter";
import type { Shown } from "@/lib/documents/draftItems";
import type { Reply } from "@/lib/documents/reply";
import { sameArea } from "@/lib/documents/sameArea";
import type { PageBox } from "./type";

/** The boxes of the shown page's areas reply, each with its letter and the area it is a note on; a box on no area is
 * one a person drew. */
export function pageBoxes(reply: Extract<Reply, { on: "areas" }> | undefined, shown: Shown): PageBox[] {
  if (reply === undefined || reply.page !== shown.page) return [];
  return reply.boxes.map((box, index) => ({
    index,
    letter: boxLetter(index),
    box,
    area: shown.areas.find((a) => a.box !== null && sameArea(a.box, box))?.area ?? null,
  }));
}
