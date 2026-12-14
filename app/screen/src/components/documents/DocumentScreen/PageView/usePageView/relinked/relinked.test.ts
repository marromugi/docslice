import { expect, it } from "vitest";
import { relinked } from "./relinked";

const box = { kind: "?", at: [0.1, 0.1, 0.2, 0.2] as [number, number, number, number], said: "x", as: "refer" as const, to: 3 };

it("puts the new link in place of the old one", () => {
  expect(relinked(box, { as: "on", to: "A" })).toEqual({ ...box, as: "on", to: "A" });
});

it("leaves no as or to behind when unlinked", () => {
  expect(relinked(box, null)).toEqual({ kind: "?", at: box.at, said: "x" });
  expect(Object.keys(relinked(box, null))).toEqual(["kind", "at", "said"]);
});
