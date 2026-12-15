import { expect, it } from "vitest";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { type AreaPlace, areaOf } from ".";

const here: At = [0, 0, 0.5, 0.5];
const there: At = [0.5, 0.5, 0.5, 0.5];
const box = (kind: string, at: At = here): DrawnBox => ({ kind, at, said: "" });
const area = (n: number, kind: string, at: At | null = here): AreaPlace => ({
  area: { n, kind, label: "", box: null, pageMdLines: null, flow: false, omitted: false },
  box: at === null ? null : box(kind, at),
});

it("is the area at the box's place, whatever kind the box is given", () => {
  const areas = [area(1, "text", there), area(2, "text")];
  for (const kind of ["text", "title", "omit", "?"]) expect(areaOf(box(kind), areas)?.area.n).toBe(2);
});

it("is none for a box anywhere else, even one of an area's kind", () => {
  expect(areaOf(box("text", [0, 0, 0.5, 0.6]), [area(1, "text"), area(2, "text", null)])).toBeNull();
});

it("is the one of the box's kind where areas share a place", () => {
  const areas = [area(1, "text"), area(2, "table")];
  expect(areaOf(box("text"), areas)?.area.n).toBe(1);
  expect(areaOf(box("table"), areas)?.area.n).toBe(2);
});

it("is none for a box of none of the kinds of the areas that share its place", () => {
  expect(areaOf(box("title"), [area(1, "text"), area(2, "table")])).toBeNull();
  expect(areaOf(box("title"), [area(1, "text"), area(2, "text"), area(3, "table")])).toBeNull();
});

it("is the first of areas alike in place and kind", () => {
  const areas = [area(1, "text"), area(2, "text")];
  expect(areaOf(box("text"), areas)?.area.n).toBe(1);
  expect(areaOf(box("title"), areas)?.area.n).toBe(1);
});
