import { expect, it } from "vitest";
import { bigEnough, toAt } from "./toAt";

const rect = { left: 100, top: 50, width: 400, height: 200 };

it("turns two points into fractions of the picture, whichever corner was first", () => {
  expect(toAt({ x: 140, y: 70 }, { x: 340, y: 170 }, rect)).toEqual([0.1, 0.1, 0.5, 0.5]);
  expect(toAt({ x: 340, y: 170 }, { x: 140, y: 70 }, rect)).toEqual([0.1, 0.1, 0.5, 0.5]);
});

it("rounds to four places", () => {
  expect(toAt({ x: 100, y: 50 }, { x: 233.33333, y: 116.66666 }, rect)).toEqual([0, 0, 0.3333, 0.3333]);
});

it("keeps a point off the picture on its edge", () => {
  expect(toAt({ x: 0, y: 0 }, { x: 900, y: 120 }, rect)).toEqual([0, 0, 1, 0.35]);
});

it("places nothing on a picture with no size", () => {
  expect(toAt({ x: 10, y: 10 }, { x: 20, y: 20 }, { left: 0, top: 0, width: 0, height: 0 })).toEqual([0, 0, 0, 0]);
});

it("takes a box of 8 pixels or more each way", () => {
  expect(bigEnough([0, 0, 0.02, 0.04], rect)).toBe(true);
  expect(bigEnough([0, 0, 0.0199, 0.04], rect)).toBe(false);
  expect(bigEnough([0, 0, 0.5, 0.0399], rect)).toBe(false);
});
