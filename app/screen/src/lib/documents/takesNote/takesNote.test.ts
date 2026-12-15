import { expect, it } from "vitest";
import type { Area } from "@/lib/documents/readPage";
import { takesNote } from "./takesNote";

const area: Area = { n: 1, kind: "text", label: "", box: null, pageMdLines: null, flow: false, omitted: false };
const box = { kind: "text", at: [0, 0, 1, 1] as [number, number, number, number], said: "" };

it("takes a note on a flow that was read, or on an area with a place on the page, and on no other", () => {
  expect(takesNote({ area: { ...area, flow: true }, box: null })).toBe(true);
  expect(takesNote({ area, box })).toBe(true);
  expect(takesNote({ area, box: null })).toBe(false);
});
