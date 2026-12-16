import { afterEach, describe, expect, it, vi } from "vitest";
import { parseDocumentPages, readDocument } from "./readDocument";

const document = { id: 1, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "", kept: true, createdAt: "2026-12-12T10:01:31.874883Z" };
const page = { n: 1, name: "Data", hidden: false, chartOnly: false, built: true, unreadable: false, doubts: 2 };

describe("parseDocumentPages", () => {
  it("reads a document and its pages as the app sends them", () => {
    expect(
      parseDocumentPages({
        document,
        pages: [page, { n: 2, name: "Secret", hidden: true, chartOnly: false, built: false, unreadable: false, doubts: null }, { ...page, n: 3, name: null, chartOnly: true, doubts: 1 }],
      }),
    ).toEqual({
      document: { ...document, kept: true, createdAt: new Date("2026-12-12T10:01:31.874883Z") },
      pages: [
        { n: 1, name: "Data", hidden: false, chartOnly: false, built: true, unreadable: false, doubts: 2 },
        { n: 2, name: "Secret", hidden: true, chartOnly: false, built: false, unreadable: false, doubts: null },
        { n: 3, name: null, hidden: false, chartOnly: true, built: true, unreadable: false, doubts: 1 },
      ],
    });
  });

  it("reads a page with no doubts", () => {
    expect(parseDocumentPages({ document, pages: [{ ...page, doubts: 0 }] })?.pages[0]?.doubts).toBe(0);
  });

  it("reads a document with no pages yet", () => {
    expect(parseDocumentPages({ document, pages: [] })?.pages).toEqual([]);
  });

  it.each([
    ["a body that is no object", null],
    ["no pages", { document }],
    ["no document", { pages: [] }],
    ["a page that is no object", { document, pages: [1] }],
    ["a page number 0", { document, pages: [{ ...page, n: 0 }] }],
    ["a page number 1.5", { document, pages: [{ ...page, n: 1.5 }] }],
    ["a name that is a number", { document, pages: [{ ...page, name: 1 }] }],
    ["a flag missing", { document, pages: [{ ...page, built: undefined }] }],
    ["a count of doubts below 0", { document, pages: [{ ...page, doubts: -1 }] }],
    ["a count of doubts as text", { document, pages: [{ ...page, doubts: "2" }] }],
  ])("refuses %s", (_, body) => {
    expect(parseDocumentPages(body)).toBeUndefined();
  });
});

describe("readDocument", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("asks api/documents/{id}, relative so it stays under the page's token", async () => {
    const fetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ document, pages: [] }))));
    vi.stubGlobal("fetch", fetch);
    const signal = new AbortController().signal;
    expect(await readDocument(7, signal)).toMatchObject({ ok: true, value: { pages: [] } });
    expect(fetch).toHaveBeenCalledWith("api/documents/7", { signal });
  });
});
