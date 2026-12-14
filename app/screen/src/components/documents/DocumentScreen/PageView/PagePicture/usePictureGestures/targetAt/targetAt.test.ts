import { expect, it } from "vitest";
import { targetAt } from "./targetAt";

const boxes = [
  { to: "A", at: [0.1, 0.1, 0.5, 0.5] as [number, number, number, number] },
  { to: "B", at: [0.2, 0.2, 0.1, 0.1] as [number, number, number, number] },
];
const areas = [
  { to: 1, at: [0, 0, 1, 1] as [number, number, number, number] },
  { to: 2, at: [0.7, 0.7, 0.2, 0.2] as [number, number, number, number] },
];

it("takes the smallest box under the point", () => {
  expect(targetAt(0.25, 0.25, boxes, areas)?.to).toBe("B");
  expect(targetAt(0.5, 0.5, boxes, areas)?.to).toBe("A");
});

it("takes the smallest area where no box is", () => {
  expect(targetAt(0.8, 0.8, boxes, areas)?.to).toBe(2);
  expect(targetAt(0.95, 0.05, boxes, areas)?.to).toBe(1);
});

it("takes nothing where there is neither", () => {
  expect(targetAt(0.95, 0.05, boxes, [])).toBeNull();
});
