import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { placeFrames } from "./placeFrames";

function area(n: number, box: Area["box"]): Area {
  return { n, kind: "text", label: `area ${String(n)}`, box, pageMdLines: null, flow: false, omitted: false };
}

it("scales each box by the picture's pixels to a page unit, across and down", () => {
  // book.xlsx page 1: size 637.5 x 411, page.png 1275 x 822.
  expect(placeFrames([area(1, [0, 0, 70, 60])], [637.5, 411], { width: 1275, height: 822 })).toEqual([
    { n: 1, kind: "text", label: "area 1", omitted: false, x: 0, y: 0, width: (70 / 637.5) * 100, height: (60 / 411) * 100, stack: 0 },
  ]);
});

it("uses the width's scale down the page too, when the picture's height is a pixel off", () => {
  const [frame] = placeFrames([area(1, [10, 20, 30, 40])], [100, 50], { width: 200, height: 101 });
  expect(frame?.x).toBeCloseTo(10);
  expect(frame?.y).toBeCloseTo((40 / 101) * 100);
  expect(frame?.height).toBeCloseTo((80 / 101) * 100);
});

it("leaves out an area with no box, and puts the largest frame first", () => {
  const frames = placeFrames([area(1, [0, 0, 10, 10]), area(2, null), area(3, [0, 0, 50, 50])], [100, 100], { width: 100, height: 100 });
  expect(frames.map((f) => f.n)).toEqual([3, 1]);
});

it("places nothing on a picture with no pixels across or down", () => {
  expect(placeFrames([area(1, [0, 0, 10, 10])], [100, 100], { width: 0, height: 0 })).toEqual([]);
  expect(placeFrames([area(1, [0, 0, 10, 10])], [100, 100], { width: 100, height: 0 })).toEqual([]);
});

it("counts the frames placed before one at the same corner, in area order for equal boxes", () => {
  // book.xlsx page 1 with A1:A2 and A1:B3 gives two areas the same box.
  const frames = placeFrames([area(2, [0, 0, 70, 60]), area(1, [0, 0, 70, 60]), area(3, [0, 0, 10, 10]), area(4, [5, 0, 10, 10])], [100, 100], {
    width: 100,
    height: 100,
  });
  expect(frames.map((f) => [f.n, f.stack])).toEqual([
    [1, 0],
    [2, 1],
    [3, 2],
    [4, 0],
  ]);
});
