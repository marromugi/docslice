import { expect, it } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { AreasReply, DrawnBox } from "@/lib/documents/reply";
import { withAreaKind } from "./withAreaKind";

const text: DrawnBox = { kind: "text", at: [0, 0, 1, 0.1], said: "" };
const flow: DrawnBox = { kind: "flow", at: [0, 0.1, 0.5, 0.5], said: "" };
const drawn: DrawnBox = { kind: "?", at: [0.6, 0.6, 0.2, 0.2], said: "ここ" };
/** Page 3 with an area under each box. */
const shown: Shown = {
  page: 3,
  size: [100, 50],
  areas: [text, flow].map((box, i) => ({ area: { n: i + 1, kind: box.kind, label: "", box: [0, 0, 1, 1], pageMdLines: null, flow: false, omitted: false }, box })),
};
const [area1, area2] = shown.areas.map(({ area, box }) => ({ area, box: box ?? text }));
if (area1 === undefined || area2 === undefined) throw new Error("the page has two areas");
const reply = (...boxes: DrawnBox[]): AreasReply => ({ on: "areas", page: 3, boxes, said: "whole", ordered: true });

it("starts the page's areas reply with a box over the area in the kind asked for, and no note", () => {
  expect(withAreaKind(undefined, shown, area1, "title")).toEqual({ on: "areas", page: 3, boxes: [{ ...text, kind: "title" }], said: "", ordered: false });
});

it("puts the box after the others, and keeps the rest of the reply", () => {
  expect(withAreaKind(reply(drawn), shown, area1, "title")).toEqual(reply(drawn, { ...text, kind: "title" }));
});

it("gives the area's note the kind in its place, keeping its words and link, so the area holds one box", () => {
  const noted = { ...flow, said: "線が抜けている", as: "on" as const, to: 1 };
  expect(withAreaKind(reply(noted, drawn), shown, area2, "figure")).toEqual(reply({ ...noted, kind: "figure" }, drawn));
});

it("changes the kind of a box that already gives the area another kind, and of no other box", () => {
  expect(withAreaKind(reply(drawn, { ...text, kind: "title" }), shown, area1, "omit")).toEqual(reply(drawn, { ...text, kind: "omit" }));
});

it("takes out a box given back the area's own kind when nothing else is on it", () => {
  expect(withAreaKind(reply({ ...text, kind: "title" }, drawn), shown, area1, "text")).toEqual({ ...reply(drawn), ordered: false });
  expect(withAreaKind({ ...reply({ ...text, kind: "title" }), said: "" }, shown, area1, "text")).toBeUndefined();
});

it("keeps a box given back the area's own kind as the note it holds, or for the layout or the link it holds", () => {
  const laid = { ...text, kind: "title", reshape: "表にする" };
  expect(withAreaKind(reply(laid), shown, area1, "text")).toEqual(reply({ ...laid, kind: "text" }));
  const noted = { ...text, kind: "title", said: "見出し" };
  expect(withAreaKind(reply(noted), shown, area1, "text")).toEqual(reply({ ...noted, kind: "text" }));
  const linked = { ...text, kind: "title", as: "refer" as const, to: "B" };
  expect(withAreaKind(reply(linked, drawn), shown, area1, "text")).toEqual(reply({ ...linked, kind: "text" }, drawn));
});

it("leaves the reply as it is for the area's own kind on an area with no box", () => {
  const current = reply(drawn);
  expect(withAreaKind(current, shown, area1, "text")).toBe(current);
  expect(withAreaKind(undefined, shown, area1, "text")).toBeUndefined();
});

it("asks for an area build left out back with the kind it was built as, and asks nothing when it is given omit", () => {
  const left = { ...area1, area: { ...area1.area, omitted: true } };
  expect(withAreaKind(undefined, shown, left, "text")).toEqual({ on: "areas", page: 3, boxes: [text], said: "", ordered: false });
  expect(withAreaKind(undefined, shown, left, "omit")).toBeUndefined();
  expect(withAreaKind(reply(drawn, { ...text, kind: "omit" }), shown, left, "omit")).toEqual({ ...reply(drawn), ordered: false });
});
