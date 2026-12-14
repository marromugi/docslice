import { expect, it } from "vitest";
import { parseList } from "./parseList";

it("keeps an item that reads as 0 or an empty string", () => {
  expect(parseList([0, "", false], (item) => item)).toEqual([0, "", false]);
});
