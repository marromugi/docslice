import { afterEach, describe, expect, it, vi } from "vitest";
import { parsePage, readPage } from "./readPage";

const area = { n: 1, kind: "text", label: "見出し", box: [0, 0, 70, 60], pageMdLines: [1, 3], flow: false, omitted: false };
const doubt = { id: "loose", what: "…", areas: [], within: null, options: null, write: null, choices: ["accept", "into", "omit"], note: null };
const flow = {
  id: "flow-2-n2",
  what: "…",
  areas: [],
  within: 2,
  options: [{ says: "いまのまま", value: "name=2 C=1" }],
  write: "合うものがなければ…",
  choices: ["accept", "set", "all"],
  note: "a note",
};
const built = {
  n: 1,
  built: true,
  chartOnly: false,
  picture: true,
  linesKept: true,
  size: [637.5, 411],
  areas: [area],
  doubts: [doubt, flow],
  pageMdLinesInNoArea: [{ key: "loose", lines: [12, 16] }],
  markdown: "見出し\n", markdownMark: null, handEdited: false, textCheck: null,
};

describe("parsePage", () => {
  it("refuses a box or size that is no finite number", () => {
    // NaN and Infinity can't come through JSON; parsePage is given them directly.
    expect(parsePage({ ...built, size: [Infinity, 411] })).toBeUndefined();
    expect(parsePage({ ...built, areas: [{ ...area, box: [0, NaN, 70, 60] }] })).toBeUndefined();
  });

  it("reads a built page with its areas, doubts and Markdown", () => {
    expect(parsePage(built)).toEqual({
      state: "built",
      n: 1,
      picture: true,
      linesKept: true,
      size: [637.5, 411],
      areas: [{ n: 1, kind: "text", label: "見出し", box: [0, 0, 70, 60], pageMdLines: [1, 3], flow: false, omitted: false }],
      doubts: [doubt, flow],
      markdown: "見出し\n", markdownMark: null, handEdited: false, textCheck: null,
    });
  });

  it("reads a page built before lines were kept, with an area that has no place and no lines", () => {
    const page = parsePage({ ...built, picture: false, linesKept: false, pageMdLinesInNoArea: null, areas: [{ ...area, box: null, pageMdLines: null }] });
    expect(page).toMatchObject({ state: "built", picture: false, linesKept: false, areas: [{ box: null, pageMdLines: null, flow: false, omitted: false }] });
  });

  it("reads what the last check of page.md found missing", () => {
    const textCheck = { missing: [{ text: "承認する", now: 0, built: 1 }, { text: "はい", now: 1, built: 2 }], current: false };
    expect(parsePage({ ...built, textCheck })).toMatchObject({ textCheck });
  });

  it("reads a page not built", () => {
    expect(
      parsePage({ n: 2, built: false, chartOnly: false, picture: false, linesKept: false, size: null, areas: null, doubts: null, pageMdLinesInNoArea: null, markdown: null, markdownMark: null, handEdited: false, textCheck: null }),
    ).toEqual({ state: "unbuilt", n: 2, markdown: null, markdownMark: null, handEdited: false, textCheck: null });
  });

  it("reads a chart-only sheet", () => {
    expect(
      parsePage({ n: 3, built: true, chartOnly: true, picture: false, linesKept: false, size: null, areas: null, doubts: [doubt], pageMdLinesInNoArea: null, markdown: "（グラフだけ）\n", markdownMark: null, handEdited: false, textCheck: null }),
    ).toEqual({ state: "chartOnly", n: 3, doubts: [doubt], markdown: "（グラフだけ）\n", markdownMark: null, handEdited: false, textCheck: null });
  });

  it.each([
    ["not an object", "page"],
    ["a page number 0", { ...built, n: 0 }],
    ["built missing", { ...built, built: undefined }],
    ["markdown as a number", { ...built, markdown: 1 }],
    ["no text check", { ...built, textCheck: undefined }],
    ["a text check that doesn't say whether it is current", { ...built, textCheck: { missing: [] } }],
    ["a missing text build wrote 0 times", { ...built, textCheck: { missing: [{ text: "x", now: 0, built: 0 }], current: true } }],
    ["no doubts on a built page", { ...built, doubts: null }],
    ["no size on a built page", { ...built, size: null }],
    ["a size of one number", { ...built, size: [637.5] }],
    ["a size of 0", { ...built, size: [0, 411] }],
    ["no areas on a built page", { ...built, areas: null }],
    ["a box of three numbers", { ...built, areas: [{ ...area, box: [0, 0, 70] }] }],
    ["a box of five numbers", { ...built, areas: [{ ...area, box: [0, 0, 70, 60, 1] }] }],
    ["a size of three numbers", { ...built, size: [637.5, 411, 1] }],
    ["lines of three numbers", { ...built, areas: [{ ...area, pageMdLines: [1, 2, 3] }] }],
    ["an area numbered 1.5", { ...built, areas: [{ ...area, n: 1.5 }] }],
    ["a box with text in it", { ...built, areas: [{ ...area, box: [0, "0", 70, 60] }] }],
    ["lines that run backwards", { ...built, areas: [{ ...area, pageMdLines: [3, 1] }] }],
    ["lines from 0", { ...built, areas: [{ ...area, pageMdLines: [0, 1] }] }],
    ["an area that says nothing of a flow", { ...built, areas: [{ ...area, flow: undefined }] }],
    ["an area with no kind", { ...built, areas: [{ ...area, kind: null }] }],
    ["a doubt about area 0", { ...built, doubts: [{ ...doubt, areas: [0] }] }],
    ["a doubt within text", { ...built, doubts: [{ ...doubt, within: "2" }] }],
    ["a doubt with no options field", { ...built, doubts: [{ ...doubt, options: undefined }] }],
    ["a doubt with an option of no value", { ...built, doubts: [{ ...flow, options: [{ says: "x" }] }] }],
    ["a doubt with a choice that is no text", { ...built, doubts: [{ ...doubt, choices: [1] }] }],
    ["a doubt with a note that is no text", { ...built, doubts: [{ ...doubt, note: 1 }] }],
  ])("refuses %s", (_, body) => {
    expect(parsePage(body)).toBeUndefined();
  });
});

describe("readPage", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("asks api/documents/{id}/pages/{n}", async () => {
    const fetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify(built))));
    vi.stubGlobal("fetch", fetch);
    const signal = new AbortController().signal;
    expect(await readPage(7, 1, signal)).toMatchObject({ ok: true, value: { state: "built" } });
    expect(fetch).toHaveBeenCalledWith("api/documents/7/pages/1", { signal });
  });
});
