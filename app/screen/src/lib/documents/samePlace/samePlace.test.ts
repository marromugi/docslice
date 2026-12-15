import { expect, it } from "vitest";
import { samePlace } from "./samePlace";

it("is the same place only when every side is the same", () => {
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0.1, 0.2, 0.3, 0.4])).toBe(true);
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0, 0.2, 0.3, 0.4])).toBe(false);
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0.1, 0, 0.3, 0.4])).toBe(false);
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0.1, 0.2, 0, 0.4])).toBe(false);
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0.1, 0.2, 0.3, 0])).toBe(false);
  expect(samePlace([0.1, 0.2, 0.3, 0.4], [0.1, 0.2, 0.3, 0.4001])).toBe(false);
});
