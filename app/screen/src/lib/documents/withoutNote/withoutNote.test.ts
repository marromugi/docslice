import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { withoutNote } from "./withoutNote";

const a: DrawnBox = { kind: "title", at: [0, 0, 1, 0.1], said: "a" };
const b: DrawnBox = { kind: "flow", at: [0, 0.1, 0.5, 0.5], said: "b" };
const c: DrawnBox = { kind: "text", at: [0.6, 0.8, 0.2, 0.1], said: "c" };

it("takes one box out", () => {
  expect(withoutNote({ on: "areas", page: 1, boxes: [a, b, c], said: "", ordered: true }, 1)).toEqual({
    on: "areas",
    page: 1,
    boxes: [a, c],
    said: "",
    ordered: true,
  });
});

it("stops reading in the boxes' order when one box is left", () => {
  expect(withoutNote({ on: "areas", page: 1, boxes: [a, b], said: "", ordered: true }, 0)).toEqual({ on: "areas", page: 1, boxes: [b], said: "", ordered: false });
});

it("takes out what was said of the whole page", () => {
  expect(withoutNote({ on: "areas", page: 1, boxes: [a], said: "whole", ordered: false }, "page")).toEqual({ on: "areas", page: 1, boxes: [a], said: "", ordered: false });
});

it("names a box pointed at by its new letter once a box before it is gone, and leaves areas as they are named", () => {
  const d: DrawnBox = { kind: "omit", at: [0, 0.9, 0.1, 0.1], said: "", as: "on", to: "C" };
  const e: DrawnBox = { kind: "note", at: [0.5, 0.9, 0.1, 0.1], said: "", as: "refer", to: 2 };
  const f: DrawnBox = { kind: "note", at: [0.7, 0.9, 0.1, 0.1], said: "", as: "on", to: "A" };
  expect(withoutNote({ on: "areas", page: 1, boxes: [a, b, c, d, e, f], said: "", ordered: false }, 1)?.boxes).toEqual([
    a,
    c,
    { ...d, to: "B" },
    e,
    f,
  ]);
});

it("takes the relation off a box that pointed at the box gone", () => {
  const d: DrawnBox = { kind: "omit", at: [0, 0.9, 0.1, 0.1], said: "x", as: "refer", to: "B" };
  expect(withoutNote({ on: "areas", page: 1, boxes: [a, b, d], said: "", ordered: false }, 1)?.boxes).toEqual([a, { kind: "omit", at: [0, 0.9, 0.1, 0.1], said: "x" }]);
  const laid: DrawnBox = { ...d, reshape: "表にする" };
  expect(withoutNote({ on: "areas", page: 1, boxes: [a, b, laid], said: "", ordered: false }, 1)?.boxes[1]).toEqual({ kind: "omit", at: [0, 0.9, 0.1, 0.1], said: "x", reshape: "表にする" });
});

it("leaves nothing when the last note goes", () => {
  expect(withoutNote({ on: "areas", page: 1, boxes: [a], said: "", ordered: false }, 0)).toBeNull();
  expect(withoutNote({ on: "areas", page: 1, boxes: [], said: "whole", ordered: false }, "page")).toBeNull();
});
