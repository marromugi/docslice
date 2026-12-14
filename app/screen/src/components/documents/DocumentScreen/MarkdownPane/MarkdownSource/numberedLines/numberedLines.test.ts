import { expect, it } from "vitest";
import { numberedLines } from "./numberedLines";

it("numbers each line from 1, and drops the empty line after a final newline", () => {
  expect(numberedLines("a\n\nb\n", null)).toEqual([
    { n: 1, text: "a", marked: false, first: false },
    { n: 2, text: "", marked: false, first: false },
    { n: 3, text: "b", marked: false, first: false },
  ]);
});

it("marks the lines given, both ends included, and the first of them", () => {
  expect(numberedLines("a\nb\nc\nd", [2, 3]).map((l) => [l.marked, l.first])).toEqual([
    [false, false],
    [true, true],
    [true, false],
    [false, false],
  ]);
});

it("reads empty Markdown as no lines", () => {
  expect(numberedLines("", null)).toEqual([]);
});
