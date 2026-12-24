import { expect, it } from "vitest";
import { linesWith } from "./linesWith";

const view = { body: "# 受付\n\n| 名 | 値 |\n|---|---|\n申込書を\n出す<sup>[1]</sup>。\n", notes: [{ line: 9, text: "原本を  持参" }] };

it("finds words on one line or over several, however they are spaced", () => {
  expect(linesWith(view, "| 名 |  値 |")).toEqual({ from: 3, to: 3 });
  expect(linesWith(view, "申込書を 出す")).toEqual({ from: 5, to: 6 });
  expect(linesWith(view, "窓口")).toBeNull();
  expect(linesWith(view, " ")).toBeNull();
});

it("finds words around a footnote's mark, and those of the footnote", () => {
  expect(linesWith(view, "出す[^注]。")).toEqual({ from: 6, to: 6 });
  expect(linesWith(view, "[^注]: 原本を 持参")).toEqual({ from: 9, to: 9 });
});
