import { answerLabel } from "@/lib/documents/answerLabel";
import type { KeptReply } from "@/lib/documents/readFeedback";
import { samePlace } from "@/lib/documents/withNote";
import type { DraftItem, Shown } from "./type";

/** Everything in the draft, one item per answer, note beside a doubt, flow written of, and note on an area. The
 * notes of a page's areas are one reply, so each is its own item. shown names the areas of the page on screen. */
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
      case "areas":
        reply.boxes.forEach((box, i) => {
          const named =
            shown?.page === reply.page ? shown.areas.find((a) => a.box !== null && samePlace(a.box, box))?.area : undefined;
          items.push({
            key: `${String(id)}-${String(i)}`,
            where: named === undefined ? `${page} · ${box.kind}` : `${page} · Area ${String(named.n)} ${named.kind}`,
            kind: box.kind,
            text: box.said,
            remove: { replyId: id, note: i },
          });
        });
        if (reply.said !== "") items.push({ key: `${String(id)}-page`, where: `${page} · the whole page`, kind: null, text: reply.said, remove: { replyId: id, note: "page" } });
        break;
      default: {
        const unknown: never = reply;
        throw new Error(`no item for reply ${JSON.stringify(unknown)}`);
      }
    }
  }
  return items;
}
