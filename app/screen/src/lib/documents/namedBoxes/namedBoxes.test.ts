import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { namedBoxes } from "./namedBoxes";

const area = (n: number): Area => ({ n, kind: "flow", label: "", box: null, pageMdLines: null, flow: false, omitted: false });
const one = (letter: string, kind: string, on: Area | null) => ({ letter, box: { kind, at: [0, 0, 1, 1] as [number, number, number, number], said: "" }, area: on });

it("names a box that gives its area another kind by the area, and any other by its letter", () => {
  expect(namedBoxes([one("A", "title", area(2)), one("B", "flow", area(2)), one("C", "title", null)]).map((b) => b.name)).toEqual(["Area 2 as title", "Box B", "Box C"]);
});

it("adds the letters of boxes that would have the same name, and of no others", () => {
  expect(namedBoxes([one("A", "title", area(2)), one("B", "title", area(3)), one("C", "title", area(2)), one("D", "omit", area(2))]).map((b) => b.name)).toEqual([
    "Area 2 as title (Box A)",
    "Area 3 as title",
    "Area 2 as title (Box C)",
    "Area 2 as omit",
  ]);
});
