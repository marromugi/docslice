import { allTakenBack } from "@/lib/documents/allTakenBack";
import type { AreasReply } from "@/lib/documents/reply";
import { sameBox } from "@/lib/documents/sameBox";

function same(a: AreasReply, b: AreasReply): boolean {
  return a.said === b.said && a.ordered === b.ordered && a.boxes.length === b.boxes.length && a.boxes.every((box, i) => b.boxes[i] !== undefined && sameBox(box, b.boxes[i]));
}

/** The areas reply the draft has to hold for the next send to leave the page with wanted, sent being what the last send
 * left it with; undefined when the page has that already, so there is nothing to send. */
export function areasToSend(page: number, wanted: AreasReply | undefined, sent: AreasReply | undefined): AreasReply | undefined {
  if (wanted === undefined) return sent === undefined ? undefined : allTakenBack(page);
  return sent !== undefined && same(wanted, sent) ? undefined : wanted;
}
