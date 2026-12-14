import { expect, it } from "vitest";
import { allTakenBack } from "@/lib/documents/allTakenBack";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox, Reply } from "@/lib/documents/reply";
import { draftItems } from "./draftItems";

function kept(id: number, reply: Reply): KeptReply {
  return { id, target: "", reply, updatedAt: "2026-12-12T00:00:00Z", sent: null };
}

const flowBox: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
const area: Area = { n: 2, kind: "flow", label: "業務フロー", box: [10, 20, 40, 25], pageMdLines: null };

const replies = [
  kept(1, { on: "answer", page: 2, id: "flow-2-n2", answer: "3" }),
  kept(2, { on: "said", page: 1, id: "charts", said: "グラフは要らない" }),
  kept(3, { on: "flow", page: 2, flow: 2, said: "開始から" }),
  kept(4, { on: "areas", page: 2, boxes: [{ ...flowBox, at: [0.1, 0.4, 0.4, 0.5] }, { kind: "?", at: [0, 0, 1, 1], said: "" }], said: "全体", ordered: false }),
];

it("lists one item per answer, note, flow, area note and page note", () => {
  expect(draftItems(replies, null)).toEqual([
    { key: "1", where: "p2 · doubt flow-2-n2", kind: null, text: "Option 3", remove: { replyId: 1 } },
    { key: "2", where: "p1 · doubt charts", kind: null, text: "グラフは要らない", remove: { replyId: 2 } },
    { key: "3", where: "p2 · flow 2", kind: "flow", text: "開始から", remove: { replyId: 3 } },
    { key: "4-0", where: "p2 · Box A flow", kind: "flow", text: "線が抜けている", remove: { replyId: 4, note: 0 } },
    { key: "4-1", where: "p2 · Box B ?", kind: "?", text: "", remove: { replyId: 4, note: 1 } },
    { key: "4-page", where: "p2 · the whole page", kind: null, text: "全体", remove: { replyId: 4, note: "page" } },
  ]);
});

it("names the area a note is on when its page is on screen", () => {
  const shown = { page: 2, areas: [{ area, box: { ...flowBox, said: "" } }] };
  expect(draftItems(replies, shown).find((item) => item.key === "4-0")?.where).toBe("p2 · Area 2 flow");
  expect(draftItems(replies, { ...shown, page: 1 }).find((item) => item.key === "4-0")?.where).toBe("p2 · Box A flow");
});

it("says what a box is to another box or area", () => {
  const omit: DrawnBox = { kind: "omit", at: [0, 0, 0.1, 0.1], said: "", as: "on", to: "A" };
  const note: DrawnBox = { kind: "note", at: [0, 0.5, 0.1, 0.1], said: "", as: "refer", to: 2 };
  const items = draftItems([kept(1, { on: "areas", page: 1, boxes: [flowBox, omit, note], said: "", ordered: false })], null);
  expect(items.map((item) => item.where)).toEqual(["p1 · Box A flow", "p1 · Box B omit, a note on Box A", "p1 · Box C note, referred to from Area 2"]);
});

it("names the area a box is linked to by the number it has now, on the page on screen", () => {
  const on = (to: number, box: [number, number, number, number]): DrawnBox => ({ kind: "note", at: [0, 0.5, 0.1, 0.1], said: "", as: "on", to, toArea: { kind: "flow", box } });
  const linked = [kept(1, { on: "areas", page: 2, boxes: [on(5, [10, 20, 40, 25]), on(2, [60, 20, 40, 25])], said: "", ordered: false })];
  const where = (page: number) => draftItems(linked, { page, areas: [{ area, box: null }] }).map((item) => item.where);
  expect(where(2)).toEqual(["p2 · Box A note, a note on Area 2", "p2 · Box B note, a note on Area 2, not on the page now"]);
  expect(where(1)).toEqual(["p2 · Box A note, a note on Area 5", "p2 · Box B note, a note on Area 2"]);
});

it("says in the screen's words that all sent before is taken back, as one item that goes as a whole", () => {
  expect(draftItems([kept(1, allTakenBack(2))], null)).toEqual([
    { key: "1", where: "p2 · the whole page", kind: null, text: "Takes back every note and box sent before", remove: { replyId: 1 } },
  ]);
});
