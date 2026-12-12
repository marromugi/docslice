import { afterEach, expect, it, vi } from "vitest";
import { getJson } from "./getJson";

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

const numbers = (body: unknown) => (Array.isArray(body) ? body.length : undefined);

it("asks url and returns what parse makes of the body", async () => {
  const fetch = answer(new Response("[1,2]"));
  const signal = new AbortController().signal;
  expect(await getJson("api/x", signal, numbers)).toEqual({ ok: true, value: 2 });
  expect(fetch).toHaveBeenCalledWith("api/x", { signal });
});

it.each([
  ["unreachable", new TypeError("Failed to fetch")],
  ["refused", new Response("refused", { status: 403 })],
  ["missing", new Response("there is no such page", { status: 404 })],
  ["server", new Response("no", { status: 500 })],
  ["malformed", new Response("not json")],
  ["malformed", new Response('{"a":1}')],
] as const)("returns %s", async (failure, response) => {
  answer(response);
  expect(await getJson("api/x", new AbortController().signal, numbers)).toEqual({ ok: false, failure });
});

it("throws on a failure it doesn't know", async () => {
  answer(new RangeError("odd"));
  await expect(getJson("api/x", new AbortController().signal, numbers)).rejects.toThrow("odd");
});

it("throws once aborted, rather than calling it unreachable", async () => {
  const controller = new AbortController();
  controller.abort();
  answer(new TypeError("aborted"));
  await expect(getJson("api/x", controller.signal, numbers)).rejects.toThrow("aborted");
});
