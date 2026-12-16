import { expect, it } from "vitest";
import { clampZoom } from "./clampZoom";

it("holds the scale between the pane's width and eight times it", () => {
  expect(clampZoom(0.5)).toBe(1);
  expect(clampZoom(1)).toBe(1);
  expect(clampZoom(2.5)).toBe(2.5);
  expect(clampZoom(8)).toBe(8);
  expect(clampZoom(20)).toBe(8);
});
