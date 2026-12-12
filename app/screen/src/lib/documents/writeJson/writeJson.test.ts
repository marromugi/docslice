import { afterEach, expect, it, vi } from "vitest";
import { writeJson } from "./writeJson";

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

const anything = (body: unknown) => body;

it("sends body as JSON with method, and returns what parse makes of the answer", async () => {
  const fetch = answer(new Response('{"reply":1}', { status: 201 }));
  expect(await writeJson("api/x", "POST", { page: 1 }, anything)).toEqual({ ok: true, value: { reply: 1 } });
  expect(fetch).toHaveBeenCalledWith("api/x", { method: "POST", headers: { "Content-Type": "application/json" }, body: '{"page":1}' });
});

it("sends no body when there is none, and reads an empty answer as null", async () => {
  const fetch = answer(new Response(null, { status: 204 }));
  expect(await writeJson("api/x/1", "DELETE", undefined, anything)).toEqual({ ok: true, value: null });
  expect(fetch).toHaveBeenCalledWith("api/x/1", { method: "DELETE" });
});

it.each([
  [new TypeError("Failed to fetch"), { ok: false, failure: "unreachable" }],
  [new Response("forbidden", { status: 403 }), { ok: false, failure: "refused" }],
  [new Response("the draft is empty: there is nothing to send\n", { status: 409 }), { ok: false, failure: "said", message: "the draft is empty: there is nothing to send" }],
  [new Response("", { status: 500 }), { ok: false, failure: "said", message: "" }],
  [new Response("not json", { status: 200 }), { ok: false, failure: "malformed" }],
] as const)("returns a failure, not throws, for %o", async (response, failure) => {
  answer(response);
  expect(await writeJson("api/x", "POST", {}, anything)).toEqual(failure);
});

it("returns malformed when parse doesn't take the answer", async () => {
  answer(new Response("{}", { status: 200 }));
  expect(await writeJson("api/x", "POST", {}, () => undefined)).toEqual({ ok: false, failure: "malformed" });
});

it("throws what isn't a failure to reach the app", async () => {
  answer(new RangeError("bug"));
  await expect(writeJson("api/x", "POST", {}, anything)).rejects.toThrow("bug");
});
