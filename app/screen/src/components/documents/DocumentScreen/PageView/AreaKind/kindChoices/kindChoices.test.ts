import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { kindChoices } from "./kindChoices";

const area = (n: number, kind: string, box: Area["box"]): Area => ({ n, kind, label: "", box, pageMdLines: null, flow: false });
const text = area(1, "text", [0, 0, 10, 5]);

it("offers every kind of area, the area's own marked as built, and omit", () => {
  expect(kindChoices(text, [text], "text")).toEqual([
    { value: "title", label: "title" },
    { value: "text", label: "text (as built)" },
    { value: "table", label: "table" },
    { value: "form", label: "form" },
    { value: "figure", label: "figure" },
    { value: "flow", label: "flow" },
    { value: "image", label: "image" },
    { value: "note", label: "note" },
    { value: "other", label: "other" },
    { value: "omit", label: "omit: leave it out of the document" },
  ]);
});

it("leaves out the kind of another area at the very place, and no kind of an area elsewhere", () => {
  const values = kindChoices(text, [text, area(2, "figure", [0, 0, 10, 5]), area(3, "table", [0, 0, 10, 6]), area(4, "note", null)], "text").map((c) => c.value);
  expect(values).not.toContain("figure");
  expect(values).toContain("table");
  expect(values).toContain("note");
});

it("offers the kind given now, even one no area has", () => {
  expect(kindChoices(text, [text], "?").at(-1)).toEqual({ value: "?", label: "?" });
  expect(kindChoices(text, [text, area(2, "figure", [0, 0, 10, 5])], "figure").map((c) => c.value)).toContain("figure");
});
