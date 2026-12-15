import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { sharesPlace } from "./sharesPlace";

const area = (n: number, kind: string, box: Area["box"]): Area => ({ n, kind, label: "", box, pageMdLines: null, flow: false, omitted: false });
const text = area(1, "text", [0, 0, 10, 5]);

it("tells an area at the very place of another, of any kind, from one alone there", () => {
  expect(sharesPlace(text, [text, area(2, "text", [0, 0, 10, 6])], [100, 50])).toBe(false);
  expect(sharesPlace(text, [text, area(2, "figure", [0, 0, 10, 5])], [100, 50])).toBe(true);
  expect(sharesPlace(text, [text, area(2, "text", [0, 0, 10, 5])], [100, 50])).toBe(true);
});

it("compares places as a box over each is put, cut at the page's edge", () => {
  const wide = area(1, "text", [0, 0, 200, 10]);
  expect(sharesPlace(wide, [wide, area(2, "figure", [0, 0, 150, 10])], [100, 50])).toBe(true);
});

it("leaves out areas with no place on the page", () => {
  expect(sharesPlace(text, [text, area(2, "text", null), area(3, "text", [0, 0, 0, 5])], [100, 50])).toBe(false);
  expect(sharesPlace(area(4, "text", null), [text], [100, 50])).toBe(false);
});
