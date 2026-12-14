import { expect, it } from "vitest";
import { targetAt } from "./targetAt";
import type { Target } from "./type";

const boxes: Target[] = [
  { to: "A", at: [0.1, 0.1, 0.5, 0.5] },
  { to: "B", at: [0.2, 0.2, 0.1, 0.1] },
];
const areas: Target[] = [
  { to: 1, at: [0, 0, 1, 1] },
  { to: 2, at: [0.7, 0.7, 0.2, 0.2] },
];

it("takes the smallest box under the point", () => {
  expect(targetAt(0.25, 0.25, boxes, areas)?.to).toBe("B");
  expect(targetAt(0.5, 0.5, boxes, areas)?.to).toBe("A");
});

it("takes the smallest area where no box is", () => {
  expect(targetAt(0.8, 0.8, boxes, areas)?.to).toBe(2);
  expect(targetAt(0.95, 0.05, boxes, areas)?.to).toBe(1);
  expect(targetAt(0.25, 0.65, boxes, areas)?.to).toBe(1);
});

it("takes nothing where there is neither", () => {
  expect(targetAt(0.95, 0.05, boxes, [])).toBeNull();
});
