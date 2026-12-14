import { expect, it } from "vitest";
import { areaKind, areaKinds, boxKinds } from "./areaKind";

it.each(["title", "text", "table", "form", "figure", "flow", "image", "note", "other"])("colors %s in its own color", (kind) => {
  expect(areaKind(kind)).toBe(`text-kind-${kind}`);
});

it.each(["chart", "", "constructor", "__proto__"])("colors an unknown kind %j as other", (kind) => {
  expect(areaKind(kind)).toBe("text-kind-other");
});

it("colors the kinds only a drawn box has", () => {
  expect(areaKind("omit")).toBe("text-kind-omit");
  expect(areaKind("?")).toBe("text-kind-unsure");
});

it("offers omit and ? for a drawn box, after the kinds of area, and not for an area", () => {
  expect(areaKinds).not.toContain("omit");
  expect(areaKinds).not.toContain("?");
  expect(boxKinds).toEqual([...areaKinds, "omit", "?"]);
});
