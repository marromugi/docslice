import { afterEach, describe, expect, it, vi } from "vitest";
import { listDocuments, parseDocuments } from "./listDocuments";

describe("parseDocuments", () => {
  it("reads the documents the app sends", () => {
    expect(
      parseDocuments({ documents: [{ id: 3, name: "deck.pptx", file: "/d/deck.pptx", work: "/w/deck", folder: "見積", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }),
    ).toEqual([{ id: 3, name: "deck.pptx", file: "/d/deck.pptx", work: "/w/deck", folder: "見積", kept: true, reviewed: false, handed: false, createdAt: new Date(Date.UTC(2026, 11, 11, 8)) }]);
  });

  it("reads an empty list", () => {
    expect(parseDocuments({ documents: [] })).toEqual([]);
  });

  it.each([
    ["not an object", "documents"],
    ["null", null],
    ["no documents field", {}],
    ["documents not an array", { documents: {} }],
    ["an item not an object", { documents: [1] }],
    ["an id not a number", { documents: [{ id: "3", name: "a", work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["an id JavaScript can't hold exactly", { documents: [{ id: 2 ** 53, name: "a", work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["an id not an integer", { documents: [{ id: 1.5, name: "a", work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a file missing", { documents: [{ id: 3, name: "a", work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a name missing", { documents: [{ id: 3, work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a work not a string", { documents: [{ id: 3, name: "a", work: 1, folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a folder missing", { documents: [{ id: 3, name: "a", file: "", work: "/w", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a folder not a string", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: null, kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a kept missing", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: "", createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a kept not true or false", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: "", kept: 1, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a reviewed not true or false", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: "", kept: true, reviewed: "no", handed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a handed not true or false", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: "", kept: true, reviewed: false, handed: "no", createdAt: "2026-12-11T08:00:00Z" }] }],
    ["no handed", { documents: [{ id: 3, name: "a", file: "", work: "/w", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" }] }],
    ["a createdAt that is no date", { documents: [{ id: 3, name: "a", work: "/w", folder: "", kept: true, reviewed: false, handed: false, createdAt: "yesterday" }] }],
  ])("refuses %s", (_, body) => {
    expect(parseDocuments(body)).toBeUndefined();
  });
});

describe("listDocuments", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  function answer(response: Response | Error) {
    const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() =>
      response instanceof Error ? Promise.reject(response) : Promise.resolve(response),
    );
    vi.stubGlobal("fetch", fetch);
    return fetch;
  }

  it("asks the relative URL api/documents, so the request stays under the page's token", async () => {
    const fetch = answer(new Response('{"documents":[]}'));
    const signal = new AbortController().signal;
    expect(await listDocuments(signal)).toEqual({ ok: true, documents: [] });
    expect(fetch).toHaveBeenCalledWith("api/documents", { signal });
  });

  it.each([
    ["unreachable", new TypeError("Failed to fetch")],
    ["refused", new Response("refused", { status: 403 })],
    ["server", new Response("no", { status: 500 })],
    ["malformed", new Response("not json")],
    ["malformed", new Response('{"documents":{}}')],
  ] as const)("returns %s", async (failure, response) => {
    answer(response);
    expect(await listDocuments(new AbortController().signal)).toEqual({ ok: false, failure });
  });

  it("throws on a failure it doesn't know", async () => {
    answer(new RangeError("odd"));
    await expect(listDocuments(new AbortController().signal)).rejects.toThrow("odd");
  });

  it("throws once aborted, rather than calling it unreachable", async () => {
    const controller = new AbortController();
    controller.abort();
    answer(new TypeError("aborted"));
    await expect(listDocuments(controller.signal)).rejects.toThrow("aborted");
  });
});
