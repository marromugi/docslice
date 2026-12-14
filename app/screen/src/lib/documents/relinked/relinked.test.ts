import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { relinked } from "./relinked";

const box: DrawnBox = { kind: "?", at: [0.1, 0.1, 0.2, 0.2], said: "x", as: "refer", to: 3 };

it("puts the new link in place of the old one", () => {
  expect(relinked(box, { as: "on", to: "A" })).toEqual({ ...box, as: "on", to: "A" });
});

it("leaves no as or to behind when unlinked", () => {
  expect(relinked(box, null)).toEqual({ kind: "?", at: box.at, said: "x" });
  expect(Object.keys(relinked(box, null))).toEqual(["kind", "at", "said"]);
});
