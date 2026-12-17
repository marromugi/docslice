import { afterEach, expect, it, vi } from "vitest";
import { setFolder } from "./setFolder";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: string, status = 200) {
  const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() => Promise.resolve(new Response(body, { status })));
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

it("sends the folder and reads back the document filed", async () => {
  const fetch = answer('{"document":{"id":3,"name":"a.xlsx","file":"/d/a.xlsx","work":"/w","folder":"見積","kept":true,"reviewed":false,"handed":false,"createdAt":"2026-12-15T08:00:00Z"}}');
  expect(await setFolder(3, "見積")).toEqual({
    ok: true,
    value: { id: 3, name: "a.xlsx", file: "/d/a.xlsx", work: "/w", folder: "見積", kept: true, reviewed: false, handed: false, createdAt: new Date(Date.UTC(2026, 11, 15, 8)) },
  });
  expect(fetch).toHaveBeenCalledWith("api/documents/3/folder", { method: "POST", headers: { "Content-Type": "application/json" }, body: '{"folder":"見積"}' });
});

it.each([["no document", "{}"], ["not an object", "[]"], ["a document missing its folder", '{"document":{"id":3,"name":"a","file":"","work":"/w","kept":true,"reviewed":false,"handed":false,"createdAt":"2026-12-15T08:00:00Z"}}']])(
  "calls an answer with %s malformed",
  async (_, body) => {
    answer(body);
    expect(await setFolder(3, "x")).toEqual({ ok: false, failure: "malformed" });
  },
);

it("passes on what the app says when it refuses", async () => {
  answer("a folder name is at most 100 characters\n", 400);
  expect(await setFolder(3, "x")).toEqual({ ok: false, failure: "said", message: "a folder name is at most 100 characters" });
});
