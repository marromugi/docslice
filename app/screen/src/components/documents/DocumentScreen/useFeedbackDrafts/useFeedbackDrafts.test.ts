// @vitest-environment jsdom
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { useFeedbackDrafts } from "./useFeedbackDrafts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const kept = (id: number, said: string) => ({ id, target: "p1 words", reply: { page: 1, said, lines: [], boxes: [] }, updatedAt: "2026-12-12T12:00:00Z" });

/** The draft read with replies, over an app that answers what is written with write, and reads again with again. */
async function draft(again: () => Response, write: () => Response) {
  let reads = 0;
  vi.stubGlobal("fetch", (_url: string, init: RequestInit | undefined) => {
    if ((init?.method ?? "GET") !== "GET") return Promise.resolve(write());
    return Promise.resolve(reads++ === 0 ? new Response(JSON.stringify({ replies: [kept(1, "before")], sends: [] })) : again());
  });
  const { result } = renderHook(() => useFeedbackDrafts(7, 1));
  await waitFor(() => {
    expect(result.current.ready).toBe(true);
  });
  return result;
}

it("tells whether the app took the words, and keeps those before when it didn't", async () => {
  let refuse = true;
  const result = await draft(
    () => new Response(null, { status: 500 }),
    () => (refuse ? new Response("the disk is full", { status: 500 }) : new Response(JSON.stringify({ reply: kept(1, "after") }))),
  );
  expect(await act(() => result.current.sayOfPage("after"))).toBe(false);
  expect(result.current.words).toBe("before");
  expect(result.current.pageSaveProblem).not.toBeNull();
  refuse = false;
  expect(await act(() => result.current.sayOfPage("after"))).toBe(true);
  expect(result.current.words).toBe("after");
  expect(result.current.pageSaveProblem).toBeNull();
});

it("reads the draft again when the app put the words beside the reply it was thought to hold", async () => {
  const result = await draft(
    () => new Response(JSON.stringify({ replies: [kept(2, "after")], sends: [{ n: 1, at: "", file: "", line: "" }] })),
    () => new Response(JSON.stringify({ reply: kept(2, "after") })),
  );
  await act(() => result.current.sayOfPage("after"));
  expect([result.current.items.map((item) => item.id), result.current.sends, result.current.ready]).toEqual([[2], 1, true]);
});

it("lets nothing be changed or sent when the draft can't be read again", async () => {
  const result = await draft(
    () => new Response("no", { status: 500 }),
    () => new Response(JSON.stringify({ reply: kept(2, "after") })),
  );
  await act(() => result.current.sayOfPage("after"));
  expect([result.current.ready, result.current.canSend]).toEqual([false, false]);
  expect(result.current.readProblem).not.toBeNull();
});

it("puts a comment on lines in place of the one on the same lines, beside the page's words, and takes it out when emptied", async () => {
  const sent: unknown[] = [];
  vi.stubGlobal("fetch", (_url: string, init: RequestInit | undefined) => {
    if ((init?.method ?? "GET") === "GET") return Promise.resolve(new Response(JSON.stringify({ replies: [kept(1, "before")], sends: [] })));
    const reply: unknown = typeof init?.body === "string" ? JSON.parse(init.body) : null;
    sent.push(reply);
    return Promise.resolve(new Response(JSON.stringify({ reply: { ...kept(1, ""), reply } })));
  });
  const { result } = renderHook(() => useFeedbackDrafts(7, 1));
  await waitFor(() => {
    expect(result.current.ready).toBe(true);
  });
  const piece = { from: 3, to: 4, text: "a\nb" };
  for (const [on, said] of [[piece, "x"], [{ ...piece, text: "c\nd" }, "y"], [piece, "z"], [piece, ""]] as const) await act(() => result.current.sayOfLines(on, said));
  const y = { from: 3, to: 4, text: "c\nd", said: "y" };
  expect(sent).toEqual(
    [[{ ...piece, said: "x" }], [{ ...piece, said: "x" }, y], [{ ...piece, said: "z" }, y], [y]].map((lines) => ({ page: 1, said: "before", lines, boxes: [] })),
  );
  expect(result.current.lines).toEqual([y]);
});
