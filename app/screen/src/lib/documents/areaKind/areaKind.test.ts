import { expect, it } from "vitest";
import { areaKind, areaKinds } from "./areaKind";

it.each(["title", "text", "table", "form", "figure", "flow", "image", "note", "other"])("colors %s in its own color", (kind) => {
  expect(areaKind(kind)).toBe(`text-kind-${kind}`);
});

it.each(["chart", "", "constructor", "__proto__"])("colors an unknown kind %j as other", (kind) => {
  expect(areaKind(kind)).toBe("text-kind-other");
});

it("colors an area left out of the document in omit's color, which is no kind to choose", () => {
  expect(areaKind("omit")).toBe("text-kind-omit");
  expect(areaKinds).not.toContain("omit");
});
