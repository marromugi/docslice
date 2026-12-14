import { answerLabel } from "@/lib/documents/answerLabel";
import { type AreaPlace, areaOf } from "@/lib/documents/areaOf";
import { boxLetter } from "@/lib/documents/boxLetter";
import { boxName } from "@/lib/documents/boxName";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { DrawnBox } from "@/lib/documents/reply";
import type { DraftItem, Shown } from "./type";

/** What a box is to another box or area, as a person reads it, with the other box named by nameOf; "" when it says
 * nothing of another. */
function relation(box: DrawnBox, nameOf: (letter: string) => string): string {
  if (box.as === undefined || box.to === undefined) return "";
  const other = typeof box.to === "string" ? nameOf(box.to) : `Area ${String(box.to)}`;
  return box.as === "on" ? `, a note on ${other}` : `, referred to from ${other}`;
}

/** Each box of a page's areas reply and where it is, as a person reads it, areas being the page's when it is the one shown. */
function boxPlaces(boxes: readonly DrawnBox[], areas: readonly AreaPlace[]): { box: DrawnBox; where: string }[] {
  const named = boxes.map((box, i) => {
    const area = areaOf(box, areas)?.area ?? null;
    return { box, area, letter: boxLetter(i), name: boxName(boxLetter(i), box, area) };
  });
  const nameOf = (letter: string) => named.find((other) => other.letter === letter)?.name ?? `Box ${letter}`;
  return named.map(({ box, area, name }) => {
    if (area === null) return { box, where: `${name} ${box.kind}${relation(box, nameOf)}` };
    return { box, where: box.kind === area.kind ? `Area ${String(area.n)} ${area.kind}` : `${name}${relation(box, nameOf)}` };
  });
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
      case "areas":
        boxPlaces(reply.boxes, shown?.page === reply.page ? shown.areas : []).forEach(({ box, where }, i) => {
          items.push({
            key: `${String(id)}-${String(i)}`,
            where: `${page} · ${where}`,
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
