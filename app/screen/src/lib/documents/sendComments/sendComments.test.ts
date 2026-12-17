import { afterEach, expect, it, vi } from "vitest";
import { sendComments } from "./sendComments";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: string, status = 200) {
  const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() => Promise.resolve(new Response(body, { status })));
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

it.each([true, false])("posts to the document's send and reads back how many were sent, and queued %s", async (queued) => {
  const fetch = answer(JSON.stringify({ sent: 2, queued }));
  expect(await sendComments(7)).toEqual({ ok: true, value: { sent: 2, queued } });
  expect(fetch).toHaveBeenCalledWith("api/documents/7/send", { method: "POST" });
});

it.each(['{"sent":2}', '{"sent":2,"queued":"yes"}', '{"queued":true}', '{"sent":-1,"queued":true}'])("calls %s malformed", async (body) => {
  answer(body);
  expect(await sendComments(7)).toEqual({ ok: false, failure: "malformed" });
});
