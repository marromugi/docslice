import { expect, it } from "vitest";
import { linesWith } from "./linesWith";

it("finds words on one line or over several, however they are spaced", () => {
  const body = "# 受付\n\n| 名 | 値 |\n|---|---|\n申込書を\n出す";
  expect(linesWith(body, "| 名 |  値 |")).toEqual({ from: 3, to: 3 });
  expect(linesWith(body, "申込書を 出す")).toEqual({ from: 5, to: 6 });
  expect(linesWith(body, "窓口")).toBeNull();
  expect(linesWith(body, " ")).toBeNull();
});
