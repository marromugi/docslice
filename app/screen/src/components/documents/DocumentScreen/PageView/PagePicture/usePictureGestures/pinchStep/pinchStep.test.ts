import { expect, it } from "vitest";
import { pinchStep } from "./pinchStep";

it("moves by how far the point between the fingers went", () => {
  expect(pinchStep([{ x: 0, y: 0 }, { x: 100, y: 0 }], [{ x: 10, y: 20 }, { x: 110, y: 20 }])).toEqual({ move: { x: 10, y: 20 }, factor: 1, at: { x: 60, y: 20 } });
});

it("zooms by how much farther apart the fingers are, about the point between them", () => {
  expect(pinchStep([{ x: 50, y: 0 }, { x: 150, y: 0 }], [{ x: 0, y: 0 }, { x: 200, y: 0 }])).toEqual({ move: { x: 0, y: 0 }, factor: 2, at: { x: 100, y: 0 } });
  expect(pinchStep([{ x: 0, y: 0 }, { x: 0, y: 200 }], [{ x: 0, y: 50 }, { x: 0, y: 150 }])).toEqual({ move: { x: 0, y: 0 }, factor: 0.5, at: { x: 0, y: 100 } });
});

it("zooms nothing from fingers on one spot", () => {
  expect(pinchStep([{ x: 5, y: 5 }, { x: 5, y: 5 }], [{ x: 0, y: 5 }, { x: 10, y: 5 }]).factor).toBe(1);
});
