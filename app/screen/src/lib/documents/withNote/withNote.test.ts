import { expect, it } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import { withNote } from "./withNote";

const a: DrawnBox = { kind: "title", at: [0, 0, 1, 0.1], said: "a" };
const b: DrawnBox = { kind: "flow", at: [0, 0.1, 0.5, 0.5], said: "b" };
/** Page 3 with an area under each box. */
const over = (...boxes: DrawnBox[]): Shown => ({
  page: 3,
  size: [100, 50],
  areas: boxes.map((box, i) => ({ area: { n: i + 1, kind: box.kind, label: "", box: null, pageMdLines: null, flow: false, omitted: false }, box })),
});

it("starts the page's areas reply with the first note", () => {
  expect(withNote(undefined, over(a), a)).toEqual({ on: "areas", page: 3, boxes: [a], said: "", ordered: false });
});

it("puts a note on another place after the others, and keeps the rest of the reply", () => {
  expect(withNote({ on: "areas", page: 3, boxes: [a], said: "whole", ordered: false }, over(a, b), b)).toEqual({
    on: "areas",
    page: 3,
    boxes: [a, b],
    said: "whole",
    ordered: false,
  });
});

it("puts a note on the same place in place of the one there, keeping the box's other members", () => {
  const related: DrawnBox = { ...a, as: "on", to: 2 };
  expect(withNote({ on: "areas", page: 3, boxes: [related, b], said: "", ordered: true }, over(a, b), { ...a, said: "new" })).toEqual({
    on: "areas",
    page: 3,
    boxes: [{ ...related, said: "new" }, b],
    said: "",
    ordered: true,
  });
});

it("keeps apart notes on two areas that share a box but not a kind", () => {
  const table: DrawnBox = { ...a, kind: "table", said: "t" };
  expect(withNote({ on: "areas", page: 3, boxes: [a], said: "", ordered: false }, over(a, table), table).boxes).toEqual([a, table]);
});

it("puts a note on an area in the box whose kind was changed, leaving the kind as changed", () => {
  const changed: DrawnBox = { ...b, kind: "title" };
  expect(withNote({ on: "areas", page: 3, boxes: [a, changed], said: "", ordered: false }, over(a, b), { ...b, said: "new" }).boxes).toEqual([a, { ...changed, said: "new" }]);
});

it("keeps the words of a box whose kind was changed where areas share its place, and puts the note in a box of its own", () => {
  const table: DrawnBox = { ...a, kind: "table", said: "" };
  const changed: DrawnBox = { ...a, kind: "note", said: "about the table" };
  expect(withNote({ on: "areas", page: 3, boxes: [changed], said: "", ordered: false }, over(a, table), a).boxes).toEqual([changed, a]);
});
