import { expect, it } from "vitest";
import { narrowest } from "./narrowest";

it("keeps a diagram at least 40rem wide, or its own width when that is less", () => {
  expect(narrowest("1052px")).toBe("min(1052px, 40rem)");
});

it("keeps a diagram with no width of its own at 40rem", () => {
  expect(narrowest("")).toBe("40rem");
});
