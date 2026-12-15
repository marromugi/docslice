import { expect, it } from "vitest";
import { allTakenBack } from "@/lib/documents/allTakenBack";
import type { AreasReply, DrawnBox } from "@/lib/documents/reply";
import { areasToSend } from "./areasToSend";

const a: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "a" };
const b: DrawnBox = { ...a, said: "b" };
const sent: AreasReply = { on: "areas", page: 1, boxes: [a, b], said: "", ordered: false };

it("sends nothing when the page is left as the last send left it", () => {
  expect(areasToSend(1, structuredClone(sent), sent)).toBeUndefined();
  expect(areasToSend(1, undefined, undefined)).toBeUndefined();
});

it.each<[string, AreasReply]>([
  ["a box more", { ...sent, boxes: [a, b, a] }],
  ["a box less", { ...sent, boxes: [a] }],
  ["a box changed", { ...sent, boxes: [a, a] }],
  ["the boxes in another order", { ...sent, boxes: [b, a] }],
  ["other words on the page", { ...sent, said: "x" }],
  ["the boxes to read in their order", { ...sent, ordered: true }],
])("sends all that is wanted for %s", (_, wanted) => {
  expect(areasToSend(1, wanted, sent)).toBe(wanted);
});

it("sends all that is wanted on a page nothing stands on", () => {
  expect(areasToSend(1, sent, undefined)).toBe(sent);
});

it("takes back all that was sent when nothing is wanted any more", () => {
  expect(areasToSend(1, undefined, sent)).toEqual(allTakenBack(1));
});
