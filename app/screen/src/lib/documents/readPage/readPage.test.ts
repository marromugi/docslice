import { afterEach, describe, expect, it, vi } from "vitest";
import { parsePage, readPage } from "./readPage";

const built = {
  n: 1,
  built: true,
  chartOnly: false,
  picture: true,
  markdown: "見出し\n", markdownMark: null, handEdited: false, textCheck: null,
};

describe("parsePage", () => {
  it("reads a built page with its Markdown", () => {
    const { markdown } = built;
    expect(parsePage(built)).toEqual({ state: "built", n: 1, picture: true, markdown, markdownMark: null, handEdited: false, textCheck: null });
    expect(parsePage({ ...built, picture: false })).toMatchObject({ state: "built", picture: false });
  });

  it("reads what the last check of page.md found missing", () => {
    const textCheck = { missing: [{ text: "承認する", now: 0, built: 1 }, { text: "はい", now: 1, built: 2 }], current: false };
    expect(parsePage({ ...built, textCheck })).toMatchObject({ textCheck });
  });

  it("reads a page not built", () => {
    expect(
      parsePage({ n: 2, built: false, chartOnly: false, picture: false, markdown: null, markdownMark: null, handEdited: false, textCheck: null }),
    ).toEqual({ state: "unbuilt", n: 2, markdown: null, markdownMark: null, handEdited: false, textCheck: null });
  });

  it("reads a chart-only sheet", () => {
    expect(
      parsePage({ n: 3, built: true, chartOnly: true, picture: false, markdown: "（グラフだけ）\n", markdownMark: null, handEdited: false, textCheck: null }),
    ).toEqual({ state: "chartOnly", n: 3, markdown: "（グラフだけ）\n", markdownMark: null, handEdited: false, textCheck: null });
  });

  it.each([
    ["not an object", "page"],
    ["a page number 0", { ...built, n: 0 }],
    ["built missing", { ...built, built: undefined }],
    ["markdown as a number", { ...built, markdown: 1 }],
    ["no text check", { ...built, textCheck: undefined }],
    ["a text check that doesn't say whether it is current", { ...built, textCheck: { missing: [] } }],
    ["a missing text build wrote 0 times", { ...built, textCheck: { missing: [{ text: "x", now: 0, built: 0 }], current: true } }],
    ["no word of a picture", { ...built, picture: undefined }],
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
