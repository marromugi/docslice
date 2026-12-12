import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { withNote } from "./withNote";

const a: DrawnBox = { kind: "title", at: [0, 0, 1, 0.1], said: "a" };
const b: DrawnBox = { kind: "flow", at: [0, 0.1, 0.5, 0.5], said: "b" };

it("starts the page's areas reply with the first note", () => {
  expect(withNote(undefined, 3, a)).toEqual({ on: "areas", page: 3, boxes: [a], said: "", ordered: false });
});

it("puts a note on another place after the others, and keeps the rest of the reply", () => {
  expect(withNote({ on: "areas", page: 3, boxes: [a], said: "whole", ordered: false }, 3, b)).toEqual({
    on: "areas",
    page: 3,
    boxes: [a, b],
    said: "whole",
    ordered: false,
  });
});

it("puts a note on the same place in place of the one there, keeping the box's other members", () => {
  const related: DrawnBox = { ...a, as: "on", to: 2 };
  expect(withNote({ on: "areas", page: 3, boxes: [related, b], said: "", ordered: true }, 3, { ...a, said: "new" })).toEqual({
    on: "areas",
    page: 3,
    boxes: [{ ...related, said: "new" }, b],
    said: "",
    ordered: true,
  });
});

it("keeps apart notes on two areas that share a box but not a kind", () => {
  const table: DrawnBox = { ...a, kind: "table", said: "t" };
  expect(withNote({ on: "areas", page: 3, boxes: [a], said: "", ordered: false }, 3, table).boxes).toEqual([a, table]);
});
