import { expect, it } from "vitest";
import type { Page } from "@/lib/documents/readPage";
import { linesOfArea } from "./linesOfArea";

const page: Page = {
  state: "built",
  n: 1,
  picture: true,
  linesKept: true,
  size: [100, 100],
  areas: [
    { n: 1, kind: "title", label: "", box: [0, 0, 10, 10], pageMdLines: [1, 3], flow: false, omitted: false },
    { n: 2, kind: "image", label: "", box: [0, 10, 10, 10], pageMdLines: null, flow: false, omitted: false },
  ],
  doubts: [],
  markdown: "", markdownMark: null, handEdited: false, textCheck: null,
};

it("gives the lines page.md holds of the area", () => {
  expect(linesOfArea(page, 1)).toEqual({ state: "lines", area: 1, lines: [1, 3] });
});

it("says when nothing in page.md was written from the area", () => {
  expect(linesOfArea(page, 2)).toEqual({ state: "notWritten", area: 2 });
});

it("says when the page was built before lines were kept, with an area selected or not", () => {
  expect(linesOfArea({ ...page, linesKept: false }, 1)).toEqual({ state: "notKept" });
  expect(linesOfArea({ ...page, linesKept: false }, null)).toEqual({ state: "notKept" });
});

it("gives none with no area selected, an area the page doesn't have, or a page with no areas", () => {
  expect(linesOfArea(page, null)).toEqual({ state: "none" });
  expect(linesOfArea(page, 9)).toEqual({ state: "none" });
  expect(linesOfArea(undefined, 1)).toEqual({ state: "none" });
  expect(linesOfArea({ state: "unbuilt", n: 1, markdown: null, markdownMark: null, handEdited: false, textCheck: null }, 1)).toEqual({ state: "none" });
});
