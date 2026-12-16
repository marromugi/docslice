import { expect, it } from "vitest";
import { edgeSpeed } from "./edgeSpeed";

it("scrolls nothing away from the edges", () => {
  expect(edgeSpeed(140, 100, 500)).toBe(0);
  expect(edgeSpeed(300, 100, 500)).toBe(0);
  expect(edgeSpeed(460, 100, 500)).toBe(0);
});

it("scrolls toward the edge the pointer is near, faster the nearer it is", () => {
  expect(edgeSpeed(120, 100, 500)).toBe(-10);
  expect(edgeSpeed(100, 100, 500)).toBe(-20);
  expect(edgeSpeed(480, 100, 500)).toBe(10);
  expect(edgeSpeed(500, 100, 500)).toBe(20);
});

it("scrolls no faster past the edge than on it", () => {
  expect(edgeSpeed(0, 100, 500)).toBe(-20);
  expect(edgeSpeed(900, 100, 500)).toBe(20);
});

it("scrolls toward the nearer edge of a pane too small to keep them apart", () => {
  expect(edgeSpeed(105, 100, 150)).toBe(-18);
  expect(edgeSpeed(145, 100, 150)).toBe(18);
});
