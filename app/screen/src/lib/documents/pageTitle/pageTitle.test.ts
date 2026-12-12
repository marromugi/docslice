import { expect, it } from "vitest";
import { pageTitle } from "./pageTitle";

it("calls a sheet by its name", () => {
  expect(pageTitle(1, "Data")).toBe("Data");
});

it.each([null, "", "  "])("calls a page with name %j by its number", (name) => {
  expect(pageTitle(3, name)).toBe("Page 3");
});
