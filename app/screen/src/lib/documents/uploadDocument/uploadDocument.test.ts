import { afterEach, expect, it, vi } from "vitest";
import { uploadDocument } from "./uploadDocument";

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

const book = new File(["PK"], "book.xlsx");
const sent = { id: 4, name: "book.xlsx", file: "/d/doc-1/book.xlsx", work: "/d/doc-1/work", folder: "", kept: true, reviewed: false, handed: false, createdAt: "2026-12-11T08:00:00Z" };
const parsed = { ...sent, kept: true, reviewed: false, handed: false, createdAt: new Date(Date.UTC(2026, 11, 11, 8)) };

it("posts the folder and the file's name, then the file, as form data to the relative URL api/documents", async () => {
  const fetch = answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 201 }));
  expect(await uploadDocument(book, "見積")).toEqual({ ok: true, document: parsed, created: true, queued: false });
  const [url, init] = fetch.mock.calls[0] ?? [];
  expect(url).toBe("api/documents");
  expect(init?.method).toBe("POST");
  const body = init?.body;
  if (!(body instanceof FormData)) throw new Error("the body is not form data");
  expect([...body.keys()]).toEqual(["folder", "name", "file"]);
  expect(body.get("folder")).toBe("見積");
  expect(body.get("name")).toBe("book.xlsx");
  expect(body.get("file")).toBe(book);
});

it("returns the document already in the list, not created, on 200", async () => {
  answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 200 }));
  expect(await uploadDocument(book, "見積")).toEqual({ ok: true, document: parsed, created: false, queued: false });
});

it("returns whether the app queued the document's slicing for herdr", async () => {
  answer(new Response(JSON.stringify({ document: sent, queued: true }), { status: 201 }));
  expect(await uploadDocument(book, "見積")).toEqual({ ok: true, document: parsed, created: true, queued: true });
});

it.each([
  ["unreachable", new TypeError("Failed to fetch")],
  ["refused", new Response("refused", { status: 403 })],
  ["too-large", new Response("too large", { status: 413 })],
  ["unsupported", new Response("only .xlsx and .pptx", { status: 415 })],
  ["server", new Response("no", { status: 500 })],
  ["server", new Response("no", { status: 404 })],
  ["malformed", new Response("not json", { status: 201 })],
  ["malformed", new Response('{"document":{"id":1},"queued":false}', { status: 201 })],
  ["malformed", new Response("[]", { status: 201 })],
  ["malformed", new Response(JSON.stringify({ document: sent }), { status: 201 })],
  ["malformed", new Response(JSON.stringify({ document: sent, queued: "yes" }), { status: 201 })],
] as const)("returns %s", async (failure, response) => {
  answer(response);
  expect(await uploadDocument(book, "見積")).toEqual({ ok: false, failure });
});

it("throws when the app calls the form malformed, as only a bug in this page sends one", async () => {
  answer(new Response("send the file as multipart/form-data", { status: 400 }));
  await expect(uploadDocument(book, "見積")).rejects.toThrow("malformed");
});

it("throws on a failure it doesn't know", async () => {
  answer(new RangeError("odd"));
  await expect(uploadDocument(book, "見積")).rejects.toThrow("odd");
});
