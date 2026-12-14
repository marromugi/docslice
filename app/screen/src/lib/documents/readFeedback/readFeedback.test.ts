import { afterEach, expect, it, vi } from "vitest";
import { readFeedback } from "./readFeedback";

afterEach(() => {
  vi.unstubAllGlobals();
});

function answer(body: unknown) {
  vi.stubGlobal("fetch", () => Promise.resolve(new Response(JSON.stringify(body))));
}

const reply = { id: 1, target: "p1 doubt loose", reply: { page: 1, id: "loose", answer: "into", area: 1 }, updatedAt: "2026-12-12T13:37:26Z", sent: null };
const send = { n: 1, at: "2026-12-12T13:37:26Z", file: "/w/sent/replies-1.json", line: "/docslice:slice …" };

it("reads the replies and the sends", async () => {
  answer({ replies: [reply, { ...reply, id: 2, sent: { n: 1, at: send.at } }], sends: [send] });
  expect(await readFeedback(7, new AbortController().signal)).toEqual({
    ok: true,
    value: {
      replies: [
        { ...reply, reply: { on: "answer", page: 1, id: "loose", answer: "into", area: 1 } },
        { ...reply, id: 2, reply: { on: "answer", page: 1, id: "loose", answer: "into", area: 1 }, sent: { n: 1, at: send.at } },
      ],
      sends: [send],
    },
  });
});

it.each([
  { replies: [], sends: null },
  { replies: [{ ...reply, sent: { n: 0, at: "" } }], sends: [] },
  { replies: [{ ...reply, reply: { page: 1 } }], sends: [] },
  { replies: [], sends: [{ ...send, line: null }] },
])("refuses %j as malformed", async (body) => {
  answer(body);
  expect(await readFeedback(7, new AbortController().signal)).toEqual({ ok: false, failure: "malformed" });
});
