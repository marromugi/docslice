import { expect, it } from "vitest";
import { clampScale, fitScale } from "./fitScale";

it("shrinks a diagram to the side that fits first", () => {
  expect(fitScale({ width: 2000, height: 1000 }, { width: 1000, height: 1000 })).toBe(0.5);
  expect(fitScale({ width: 1000, height: 2000 }, { width: 1000, height: 1000 })).toBe(0.5);
});

it("leaves a diagram that already fits at its own size", () => {
  expect(fitScale({ width: 200, height: 100 }, { width: 1000, height: 1000 })).toBe(1);
});

it("keeps the scale within its limits", () => {
  expect(fitScale({ width: 100_000, height: 10 }, { width: 100, height: 100 })).toBe(0.1);
  expect(fitScale({ width: 100, height: 100 }, { width: 0, height: 0 })).toBe(0.1);
  expect(clampScale(20)).toBe(8);
  expect(clampScale(0.5)).toBe(0.5);
});
