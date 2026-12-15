import { isAllTakenBack } from "@/lib/documents/allTakenBack";
import { answerLabel } from "@/lib/documents/answerLabel";
import { type AreaPlace, areaOf } from "@/lib/documents/areaOf";
import { boxLetter } from "@/lib/documents/boxLetter";
import { linkedArea } from "@/lib/documents/linkedArea";
import { namedBoxes } from "@/lib/documents/namedBoxes";
import { overlapped } from "@/lib/documents/overlapped";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { DrawnBox } from "@/lib/documents/reply";
import type { DraftItem, Shown } from "./type";

/** The area box is linked to, as a person reads it: by the number it has now among areas, its page's, else, when those
 * aren't at hand (null), by the one it had when it was linked to. */
function areaNamed(box: DrawnBox, areas: readonly AreaPlace[] | null): string {
  const now = areas === null ? box.to : linkedArea(box, areas.map((a) => a.area))?.n;
  return now === undefined ? `Area ${String(box.to)}, not on the page now` : `Area ${String(now)}`;
}

/** What a box is to another box or area, as a person reads it, with the other box named by nameOf; "" when it says
 * nothing of another. areas are its page's, null when that isn't the page shown. */
function relation(box: DrawnBox, nameOf: (letter: string) => string, areas: readonly AreaPlace[] | null): string {
  if (box.as === undefined || box.to === undefined) return "";
  const other = typeof box.to === "string" ? nameOf(box.to) : areaNamed(box, areas);
  return box.as === "on" ? `, a note on ${other}` : `, referred to from ${other}`;
}

/** Each box of a page's areas reply and where it is, as a person reads it, areas being the page's when it is the one
 * shown, else null. */
function boxPlaces(boxes: readonly DrawnBox[], areas: readonly AreaPlace[] | null): { box: DrawnBox; where: string }[] {
  const named = namedBoxes(boxes.map((box, i) => ({ box, area: areaOf(box, areas ?? [])?.area ?? null, letter: boxLetter(i) })));
  const nameOf = (letter: string) => named.find((other) => other.letter === letter)?.name ?? `Box ${letter}`;
  return named.map(({ box, area, name }) => {
    if (area === null) return { box, where: `${name} ${box.kind}${relation(box, nameOf, areas)}` };
    return { box, where: box.kind === area.kind ? `Area ${String(area.n)} ${area.kind}` : `${name}${relation(box, nameOf, areas)}` };
  });
}

/** Whether box overlaps none of the areas of the page it is on, the one shown. */
function overNone(box: DrawnBox, { areas, size }: Shown): boolean {
  const there = areas.map(({ area }) => area);
  return overlapped(box.at, there, size).length === 0;
}

/** Everything the replies hold, one item per answer, note beside a doubt, flow written of, and box over a page: a note
 * on an area, or one a person drew. The boxes of a page are one reply, so each is its own item, named by the area it
 * is on when its page is the one shown, else by its letter. */
export function draftItems(replies: readonly KeptReply[], shown: Shown | null): DraftItem[] {
  const items: DraftItem[] = [];
  for (const { id, reply } of replies) {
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
        if (isAllTakenBack(reply)) {
          items.push({ key: String(id), where: `${page} · the whole page`, kind: null, text: "Takes back every note and box sent before", remove: { replyId: id } });
          break;
        }
        const here = shown?.page === reply.page ? shown : null;
        boxPlaces(reply.boxes, here?.areas ?? null).forEach(({ box, where }, i) => {
          items.push({
            key: `${String(id)}-${String(i)}`,
            where: `${page} · ${where}`,
            kind: box.kind,
            text: box.said,
            ...(box.reshape === undefined ? {} : { layout: box.reshape }),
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
