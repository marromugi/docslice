import { expect, it } from "vitest";
import type { AreaPlace } from "@/lib/documents/areaOf";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { boxOnArea } from "./boxOnArea";

const here: At = [0, 0, 0.5, 0.5];
const there: At = [0.5, 0.5, 0.5, 0.5];
const text: DrawnBox = { kind: "text", at: here, said: "" };
const table: DrawnBox = { kind: "table", at: there, said: "" };
const title = (at: At): DrawnBox => ({ kind: "title", at, said: "x" });
const over = (...boxes: DrawnBox[]): AreaPlace[] => boxes.map((box, i) => ({ area: { n: i + 1, kind: box.kind, label: "", box: null, pageMdLines: null, flow: false, omitted: false }, box }));

it("finds the first box of the area's own kind, before one whose kind was changed", () => {
  expect(boxOnArea([title(there), title(here), { ...text, said: "a" }, text], over(text, table), text)).toBe(2);
});

it("finds the first box whose kind was changed when none is of the area's own", () => {
  expect(boxOnArea([title(there), title(here), title(here)], over(text, table), text)).toBe(1);
});

it("finds the same box for areas alike in place and kind", () => {
  expect(boxOnArea([title(here)], over(text, text), { ...text, said: "new" })).toBe(0);
});

it("finds none when no box is on the area, or none that can be told to be", () => {
  expect(boxOnArea([title(there)], over(text, { ...text, at: there }), text)).toBe(-1);
  expect(boxOnArea([title(there), { ...text, at: [0, 0, 0.5, 0.6] }], over(text, table), text)).toBe(-1);
  expect(boxOnArea([title(here)], over(text, { ...table, at: here }), text)).toBe(-1);
});
