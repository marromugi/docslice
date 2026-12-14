import { expect, it } from "vitest";
import type { AreaPlace } from "@/lib/documents/boxAreas";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { boxOnArea } from "./boxOnArea";

const at: At = [0, 0, 0.5, 0.5];
const text: DrawnBox = { kind: "text", at, said: "" };
const table: DrawnBox = { kind: "table", at, said: "" };
const place = (n: number, box: DrawnBox): AreaPlace => ({ area: { n, kind: box.kind, label: "", box: null, pageMdLines: null }, box });

it("finds the first box on the area, past the boxes on others or on none", () => {
  expect(boxOnArea([null, place(1, text), place(2, table), place(2, table)], { ...table, said: "x" })).toBe(2);
});

it("finds none when no box is on the area", () => {
  expect(boxOnArea([null, place(1, text)], table)).toBe(-1);
});
