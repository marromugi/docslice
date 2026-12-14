import { answerLabel } from "@/lib/documents/answerLabel";
import { type AreaPlace, areaOf } from "@/lib/documents/areaOf";
import { boxLetter } from "@/lib/documents/boxLetter";
import { namedBoxes } from "@/lib/documents/namedBoxes";
import { overlapped } from "@/lib/documents/overlapped";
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
  const named = namedBoxes(boxes.map((box, i) => ({ box, area: areaOf(box, areas)?.area ?? null, letter: boxLetter(i) })));
  const nameOf = (letter: string) => named.find((other) => other.letter === letter)?.name ?? `Box ${letter}`;
  return named.map(({ box, area, name }) => {
    if (area === null) return { box, where: `${name} ${box.kind}${relation(box, nameOf)}` };
    return { box, where: box.kind === area.kind ? `Area ${String(area.n)} ${area.kind}` : `${name}${relation(box, nameOf)}` };
  });
}

/** Whether box overlaps none of the areas of the page it is on, the one shown. */
function overNone(box: DrawnBox, { areas, size }: Shown): boolean {
  const there = areas.map(({ area }) => area);
  return overlapped(box.at, there, size).length === 0;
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
        const here = shown?.page === reply.page ? shown : null;
        boxPlaces(reply.boxes, here?.areas ?? []).forEach(({ box, where }, i) => {
          items.push({
            key: `${String(id)}-${String(i)}`,
            where: `${page} · ${where}`,
            kind: box.kind,
            text: box.said,
            overNoArea: here === null ? undefined : overNone(box, here),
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
