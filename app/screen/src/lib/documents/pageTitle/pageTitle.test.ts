import { expect, it } from "vitest";
import { pageTitle } from "./pageTitle";

it("calls a sheet by its name, and any other page by its title", () => {
  expect(pageTitle({ n: 1, name: "Data", title: "受付" })).toBe("Data");
  expect(pageTitle({ n: 1, name: "", title: "受付" })).toBe("受付");
});

it("calls a page with neither by its number", () => {
  expect(pageTitle({ n: 3, name: "  ", title: "" })).toBe("Page 3");
});
