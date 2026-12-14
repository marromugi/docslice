import { answerLabel } from "@/lib/documents/answerLabel";
import { boxAreas } from "@/lib/documents/boxAreas";
import { boxLetter } from "@/lib/documents/boxLetter";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";
import type { DraftItem, Shown } from "./type";

/** What a box is to another box or area, as a person reads it; "" when it says nothing of another. */
function relation(box: DrawnBox): string {
  if (box.as === undefined || box.to === undefined) return "";
  const other = typeof box.to === "string" ? `Box ${box.to}` : `Area ${String(box.to)}`;
  return box.as === "on" ? `, a note on ${other}` : `, referred to from ${other}`;
}

/** The area a box is on as a person reads it, with the kind the box gives it and what it is to another box or area when
 * that kind is not the area's own. */
function onArea(area: Area, box: DrawnBox): string {
  const name = `Area ${String(area.n)} ${area.kind}`;
  return box.kind === area.kind ? name : `${name}, marked ${box.kind}${relation(box)}`;
}

/** Everything in the draft, one item per answer, note beside a doubt, flow written of, and box over a page: a note
 * on an area, or one a person drew. The boxes of a page are one reply, so each is its own item, named by the area it
 * is on when its page is the one shown, else by its letter. */
export function draftItems(replies: readonly KeptReply[], shown: Shown | null): DraftItem[] {
  const items: DraftItem[] = [];
  for (const { id, reply, sent } of replies) {
    if (sent !== null) continue;
    const page = `p${String(reply.page)}`;
    switch (reply.on) {
      case "answer":
        items.push({ key: String(id), where: `${page} · doubt ${reply.id}`, kind: null, text: answerLabel(reply), remove: { replyId: id } });
        break;
      case "said":
        items.push({ key: String(id), where: `${page} · doubt ${reply.id}`, kind: null, text: reply.said, remove: { replyId: id } });
        break;
      case "flow":
        items.push({ key: String(id), where: `${page} · flow ${String(reply.flow)}`, kind: "flow", text: reply.said, remove: { replyId: id } });
        break;
      case "areas": {
        const on = shown?.page === reply.page ? boxAreas(reply.boxes, shown.areas) : [];
        reply.boxes.forEach((box, i) => {
          const named = on[i]?.area;
          items.push({
            key: `${String(id)}-${String(i)}`,
            where: `${page} · ${named === undefined ? `Box ${boxLetter(i)} ${box.kind}${relation(box)}` : onArea(named, box)}`,
            kind: box.kind,
            text: box.said,
            remove: { replyId: id, note: i },
          });
        });
        if (reply.said !== "") items.push({ key: `${String(id)}-page`, where: `${page} · the whole page`, kind: null, text: reply.said, remove: { replyId: id, note: "page" } });
        break;
      }
      default: {
        const unknown: never = reply;
        throw new Error(`no item for reply ${JSON.stringify(unknown)}`);
      }
    }
  }
  return items;
}
