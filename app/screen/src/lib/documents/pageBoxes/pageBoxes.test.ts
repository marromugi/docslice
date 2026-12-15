import { expect, it } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";
import { pageBoxes } from "./pageBoxes";

const area: Area = { n: 2, kind: "flow", label: "業務フロー", box: [10, 20, 40, 25], pageMdLines: null, flow: false, omitted: false };
const placed: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "" };
const note: DrawnBox = { ...placed, said: "線が抜けている" };
const drawn: DrawnBox = { kind: "omit", at: [0.9, 0.95, 0.1, 0.05], said: "" };
const shown: Shown = { page: 1, size: [100, 50], areas: [{ area, box: placed }] };

it("letters the boxes and names the area each note is on", () => {
  expect(pageBoxes({ on: "areas", page: 1, boxes: [note, drawn], said: "", ordered: false }, shown)).toEqual([
    { index: 0, letter: "A", box: note, area, linkedTo: undefined },
    { index: 1, letter: "B", box: drawn, area: null, linkedTo: undefined },
  ]);
});

it("names what a box is linked to by the letter or the number it has now", () => {
  const linked = (to: string | number, box?: [number, number, number, number]): DrawnBox => ({ ...drawn, as: "on", to, ...(box === undefined ? {} : { toArea: { kind: "flow", box } }) });
  const boxes = [drawn, linked("A"), linked(2), linked(5, [10, 20, 40, 25]), linked(2, [60, 20, 40, 25])];
  expect(pageBoxes({ on: "areas", page: 1, boxes, said: "", ordered: false }, shown).map((b) => b.linkedTo)).toEqual([undefined, "A", 2, 2, undefined]);
});

it("has none for no reply, or another page's", () => {
  expect(pageBoxes(undefined, shown)).toEqual([]);
  expect(pageBoxes({ on: "areas", page: 2, boxes: [drawn], said: "", ordered: false }, shown)).toEqual([]);
});

it("names the area a box is on though its kind was changed", () => {
  const title: DrawnBox = { ...note, kind: "title" };
  expect(pageBoxes({ on: "areas", page: 1, boxes: [title], said: "", ordered: false }, shown)[0]?.area).toBe(area);
});
