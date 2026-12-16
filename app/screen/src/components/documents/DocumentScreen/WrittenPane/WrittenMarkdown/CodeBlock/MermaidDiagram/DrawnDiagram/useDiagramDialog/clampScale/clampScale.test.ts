import { expect, it } from "vitest";
import { clampScale } from "./clampScale";

it("holds the scale between 10% and 800%", () => {
  expect(clampScale(0.01)).toBe(0.1);
  expect(clampScale(0.5)).toBe(0.5);
  expect(clampScale(20)).toBe(8);
});
