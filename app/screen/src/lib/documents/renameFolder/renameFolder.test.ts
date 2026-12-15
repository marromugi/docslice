import { afterEach, expect, it, vi } from "vitest";
import { renameFolder } from "./renameFolder";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: string) {
  const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() => Promise.resolve(new Response(body)));
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

it("sends both names and reads how many moved", async () => {
  const fetch = answer('{"moved":2}');
  expect(await renameFolder("old", "new")).toEqual({ ok: true, value: 2 });
  expect(fetch).toHaveBeenCalledWith("api/folders/rename", { method: "POST", headers: { "Content-Type": "application/json" }, body: '{"from":"old","to":"new"}' });
});

it.each([["no count", "{}"], ["a count not a number", '{"moved":"2"}'], ["a count not whole", '{"moved":1.5}'], ["not an object", "2"]])(
  "calls an answer with %s malformed",
  async (_, body) => {
    answer(body);
    expect(await renameFolder("old", "new")).toEqual({ ok: false, failure: "malformed" });
  },
);
