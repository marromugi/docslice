import { afterEach, expect, it, vi } from "vitest";
import { setReviewed } from "./setReviewed";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: string, status = 200) {
  const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() => Promise.resolve(new Response(body, { status })));
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

it("sends the mark and reads back the document marked", async () => {
  const fetch = answer('{"document":{"id":3,"name":"a.xlsx","file":"/d/a.xlsx","work":"/w","folder":"","kept":true,"reviewed":true,"handed":false,"createdAt":"2026-12-15T08:00:00Z"}}');
  expect(await setReviewed(3, true)).toEqual({
    ok: true,
    value: { id: 3, name: "a.xlsx", file: "/d/a.xlsx", work: "/w", folder: "", kept: true, reviewed: true, handed: false, createdAt: new Date(Date.UTC(2026, 11, 15, 8)) },
  });
  expect(fetch).toHaveBeenCalledWith("api/documents/3/reviewed", { method: "POST", headers: { "Content-Type": "application/json" }, body: '{"reviewed":true}' });
});

it("calls an answer with no document malformed", async () => {
  answer("{}");
  expect(await setReviewed(3, false)).toEqual({ ok: false, failure: "malformed" });
});
