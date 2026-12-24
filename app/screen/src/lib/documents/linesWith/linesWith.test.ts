import { expect, it } from "vitest";
import { linesWith } from "./linesWith";

const view = { body: "# 受付\n\n| 名 | 値 |\n|---|---|\n申込書を\n出す<sup>[1]</sup>。\n", notes: [{ line: 9, text: "原本を  持参" }] };

it("finds words on one line or over several, however they are spaced", () => {
  expect(linesWith(view, ["| 名 |  値 |"])).toEqual([{ from: 3, to: 3 }]);
  expect(linesWith(view, ["申込書を 出す"])).toEqual([{ from: 5, to: 6 }]);
  expect(linesWith(view, ["窓口"])).toEqual([null]);
  expect(linesWith(view, [" "])).toEqual([null]);
});

it("finds words around a footnote's mark, and those of the footnote", () => {
  expect(linesWith(view, ["出す[^注]。"])).toEqual([{ from: 6, to: 6 }]);
  expect(linesWith(view, ["[^注]: 原本を 持参"])).toEqual([{ from: 9, to: 9 }]);
});

it("takes, of words in several places, those by the words that are in one", () => {
  const twice = { body: "# 備考 印字\n\n備考\n\n| 帳票名 |\n| 印字 |\n| 備考 |\n", notes: [] };
  expect(linesWith(twice, ["印字", "備考", "帳票名"]).map((l) => l?.from)).toEqual([6, 3, 5]);
  expect(linesWith(twice, ["備考"])).toEqual([{ from: 1, to: 1 }]);
});
