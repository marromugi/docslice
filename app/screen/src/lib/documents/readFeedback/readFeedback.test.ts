import { afterEach, expect, it, vi } from "vitest";
import { readFeedback } from "./readFeedback";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: unknown) {
  vi.stubGlobal("fetch", () => Promise.resolve(new Response(JSON.stringify(body))));
}

const reply = { id: 1, target: "p1 words", reply: { page: 1, said: "表にする", lines: [], boxes: [] }, updatedAt: "2026-12-12T13:37:26Z" };
const send = { n: 1, at: "2026-12-12T13:37:26Z", file: "/w/sent/replies-1.json", line: "/docslice:slice …" };

it("reads the replies and the sends", async () => {
  answer({ replies: [reply, { ...reply, id: 2 }], sends: [send] });
  expect(await readFeedback(7, new AbortController().signal)).toEqual({
    ok: true,
    value: {
      replies: [
        reply,
        { ...reply, id: 2 },
      ],
      sends: [send],
    },
  });
});

it.each([
  { replies: [], sends: null },
  { replies: [{ ...reply, updatedAt: null }], sends: [] },
  { replies: [{ ...reply, reply: { page: 1 } }], sends: [] },
  { replies: [], sends: [{ ...send, line: null }] },
])("refuses %j as malformed", async (body) => {
  answer(body);
  expect(await readFeedback(7, new AbortController().signal)).toEqual({ ok: false, failure: "malformed" });
});
