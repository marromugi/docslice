import { expect, it } from "vitest";
import { areaKind } from "./areaKind";

it.each(["title", "text", "table", "form", "figure", "flow", "image", "note", "other"])("colors %s in its own color", (kind) => {
  expect(areaKind(kind)).toBe(`text-kind-${kind}`);
});

it.each(["chart", "", "constructor", "__proto__"])("colors an unknown kind %j as other", (kind) => {
  expect(areaKind(kind)).toBe("text-kind-other");
});
