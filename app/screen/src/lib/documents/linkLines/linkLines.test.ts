import { expect, it } from "vitest";
import type { At } from "@/lib/documents/reply";
import { linkLines } from "./linkLines";

const at = (left: number, top: number): At => [left, top, 0.2, 0.2];

it("runs a line from each linked box to the centre of the box or area it is linked to", () => {
  const placed = [
    { index: 1, letter: "B", kind: "?", said: "", at: at(0, 0), as: "on" as const, to: "C" },
    { index: 2, letter: "C", kind: "omit", said: "", at: at(0.4, 0.4), as: "refer" as const, to: 3 },
    { index: 3, letter: "D", kind: "note", said: "", at: at(0.6, 0) },
  ];
  expect(linkLines(placed, [], [{ to: 3, at: at(0.8, 0.8) }])).toEqual([
    { index: 1, letter: "B", kind: "?", as: "on", to: "Box C", from: [0.1, 0.1], end: [0.5, 0.5] },
    { index: 2, letter: "C", kind: "omit", as: "refer", to: "Area 3", from: [0.5, 0.5], end: [0.9, 0.9] },
  ]);
});

it("finds a box that is not drawn, one on an area, among the page's boxes, by its name", () => {
  const placed = [{ index: 1, letter: "B", kind: "?", said: "", at: at(0, 0), as: "on" as const, to: "A" }];
  expect(linkLines(placed, [{ to: "Z", name: "Box Z", at: at(0, 0.4) }, { to: "A", name: "Area 2 as title", at: at(0.4, 0) }], [])[0]).toMatchObject({ to: "Area 2 as title", end: [0.5, 0.1] });
});

it("draws no line to something not on the picture", () => {
  const placed = [{ index: 0, letter: "A", kind: "?", said: "", at: at(0, 0), as: "on" as const, to: 9 }];
  expect(linkLines(placed, [], [])).toEqual([]);
});
