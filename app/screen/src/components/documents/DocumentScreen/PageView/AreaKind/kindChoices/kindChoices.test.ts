import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { kindChoices } from "./kindChoices";

const area = (n: number, kind: string, box: Area["box"]): Area => ({ n, kind, label: "", box, pageMdLines: null, flow: false, omitted: false });
const text = area(1, "text", [0, 0, 10, 5]);

it("offers every kind of area, the area's own marked as built, and omit", () => {
  expect(kindChoices(text, "text")).toEqual([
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

it("offers the kind given now, even one no area has", () => {
  expect(kindChoices(text, "?").at(-1)).toEqual({ value: "?", label: "?" });
});
