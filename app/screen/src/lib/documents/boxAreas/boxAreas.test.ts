import { expect, it } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { boxAreas } from "./boxAreas";

const here: At = [0, 0, 0.5, 0.5];
const there: At = [0.5, 0.5, 0.5, 0.5];
const box = (kind: string, at: At = here): DrawnBox => ({ kind, at, said: "" });
const area = (n: number, kind: string, at: At | null = here): Shown["areas"][number] => ({
  area: { n, kind, label: "", box: null, pageMdLines: null },
  box: at === null ? null : box(kind, at),
});
/** The number of the area each box is on. */
const on = (boxes: DrawnBox[], areas: Shown["areas"]) => boxAreas(boxes, areas).map((place) => place?.area.n ?? null);

it("keeps a box on the area at its place whatever kind it is given", () => {
  const areas = [area(1, "text", there), area(2, "text")];
  for (const kind of ["text", "title", "omit", "?"]) expect(on([box(kind)], areas)).toEqual([2]);
});

it("puts a box anywhere else on no area, even one of an area's kind", () => {
  expect(on([box("text", [0, 0, 0.5, 0.6])], [area(1, "text"), area(2, "text", null)])).toEqual([null]);
});

it("tells areas that share a place apart by the kind of the box on each, in whatever order the boxes are", () => {
  const areas = [area(1, "text"), area(2, "table")];
  expect(on([box("table"), box("text")], areas)).toEqual([2, 1]);
});

it("puts a box of another kind on the area there no box is on, though a later box is of its own kind", () => {
  const areas = [area(1, "text"), area(2, "table")];
  expect(on([box("title"), box("text")], areas)).toEqual([2, 1]);
  expect(on([box("title"), box("table")], areas)).toEqual([1, 2]);
});

it("puts boxes of other kinds on the areas there in order, and one more on none", () => {
  const areas = [area(1, "text"), area(2, "table")];
  expect(on([box("title"), box("omit"), box("note")], areas)).toEqual([1, 2, null]);
});

it("puts a second box of another kind on no area, once the area has one", () => {
  expect(on([box("text"), box("title")], [area(1, "text")])).toEqual([1, null]);
});

it("puts every box of the area's own kind on it", () => {
  expect(on([box("text"), box("text")], [area(1, "text")])).toEqual([1, 1]);
});

it("takes areas alike in place and kind as one, the first", () => {
  expect(on([box("text"), box("title")], [area(1, "text"), area(2, "text")])).toEqual([1, null]);
  expect(on([box("title"), box("note")], [area(1, "text"), area(2, "text")])).toEqual([1, null]);
});
