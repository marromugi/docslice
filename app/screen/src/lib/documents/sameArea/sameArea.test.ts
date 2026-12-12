import { expect, it } from "vitest";
import { sameArea } from "./sameArea";

it("is the same area only at the same place with the same kind", () => {
  const a = { kind: "text", at: [0, 0, 0.5, 0.5] as [number, number, number, number], said: "a" };
  expect(sameArea(a, { ...a, said: "b" })).toBe(true);
  expect(sameArea(a, { ...a, kind: "table" })).toBe(false);
  expect(sameArea(a, { ...a, at: [0, 0, 0.5, 0.6] })).toBe(false);
});
