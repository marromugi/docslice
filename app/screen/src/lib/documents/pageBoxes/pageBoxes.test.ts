import { expect, it } from "vitest";
import { pageBoxes } from "./pageBoxes";

it("letters the boxes in their order, and has none without words", () => {
  expect(pageBoxes({ on: "words", page: 1, said: "", boxes: [{ at: [0, 0, 1, 1], said: "表" }, { at: [0, 0, 0.5, 1], said: "" }] })).toEqual([
    { index: 0, letter: "A", at: [0, 0, 1, 1], said: "表" },
    { index: 1, letter: "B", at: [0, 0, 0.5, 1], said: "" },
  ]);
  expect(pageBoxes(undefined)).toEqual([]);
});
