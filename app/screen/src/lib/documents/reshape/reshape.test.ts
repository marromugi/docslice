import { expect, it } from "vitest";
import { reshape } from "./reshape";

const at: [number, number, number, number] = [0.2, 0.3, 0.4, 0.2];
const smallest = { width: 0.05, height: 0.05 };

it("moves the whole box and keeps its size", () => {
  expect(reshape(at, "move", 0.1, -0.1, smallest)).toEqual([0.3, 0.2, 0.4, 0.2]);
});

it("keeps a moved box on the picture", () => {
  expect(reshape(at, "move", 0.9, 0.9, smallest)).toEqual([0.6, 0.8, 0.4, 0.2]);
  expect(reshape(at, "move", -1, -1, smallest)).toEqual([0, 0, 0.4, 0.2]);
});

it("moves only the sides a handle holds", () => {
  expect(reshape(at, "e", 0.1, 0.5, smallest)).toEqual([0.2, 0.3, 0.5, 0.2]);
  expect(reshape(at, "n", 0.5, -0.1, smallest)).toEqual([0.2, 0.2, 0.4, 0.3]);
  expect(reshape(at, "sw", 0.1, 0.1, smallest)).toEqual([0.3, 0.3, 0.3, 0.3]);
  expect(reshape(at, "nw", -0.1, -0.1, smallest)).toEqual([0.1, 0.2, 0.5, 0.3]);
});

it("stops a side on the picture's edge, and at the smallest size from the other side", () => {
  expect(reshape(at, "se", 1, 1, smallest)).toEqual([0.2, 0.3, 0.8, 0.7]);
  expect(reshape(at, "w", 0.9, 0, smallest)).toEqual([0.55, 0.3, 0.05, 0.2]);
  expect(reshape(at, "s", 0, -0.9, smallest)).toEqual([0.2, 0.3, 0.4, 0.05]);
  expect(reshape(at, "n", 0, 0.9, smallest)).toEqual([0.2, 0.45, 0.4, 0.05]);
});

it("keeps the side a handle doesn't hold where it was, and the box on the picture", () => {
  const [left, , width] = reshape([0.5, 0.5, 0.5, 0.2], "w", -0.00005, 0, { width: 0.01, height: 0.01 });
  expect(left + width).toBeCloseTo(1, 10);
});

it("lets a box already smaller than the smallest size keep it, and not shrink further", () => {
  expect(reshape([0.5, 0.5, 0.01, 0.01], "e", -0.5, 0, smallest)).toEqual([0.5, 0.5, 0.01, 0.01]);
});
