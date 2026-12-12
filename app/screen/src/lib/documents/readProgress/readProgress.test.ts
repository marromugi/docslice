import { afterEach, describe, expect, it, vi } from "vitest";
import { parseProgress, readProgress } from "./readProgress";

/** A run as the app answers it, with fields to override. */
function run(fields: Record<string, unknown>) {
  return {
    run: "352f63ba94d1c30e",
    cmd: "build",
    state: "running",
    startedAt: "2026-12-11T10:18:48.94Z",
    lastAt: "2026-12-11T10:18:49Z",
    endedAt: null,
    error: null,
    pages: [1, 2, 3],
    pagesDone: [1],
    ...fields,
  };
}

function answer(state: string, ...runs: unknown[]) {
  return { state, running: 0, done: 0, failed: 0, skippedLines: 0, runs };
}

describe("parseProgress", () => {
  it("leaves out of runs an older run not as the app writes it, and still reads the newest", () => {
    expect(parseProgress(answer("running", run({}), run({ state: "done" }), run({ cmd: "grid", state: "done", endedAt: "2026-12-11T10:19:00Z" })))).toMatchObject({
      state: "running",
      runs: [{ cmd: "build" }, { cmd: "grid" }],
    });
  });

  it("reads a document with no runs", () => {
    expect(parseProgress(answer("none"))).toEqual({ state: "none", runs: [] });
  });

  it("reads a running run with its pages, times whose trailing zeros were dropped included", () => {
    expect(parseProgress(answer("running", run({}), run({ cmd: "grid", state: "done", endedAt: "2026-12-11T10:19:00Z" })))).toEqual({
      state: "running",
      cmd: "build",
      pages: [1, 2, 3],
      pagesDone: [1],
      lastAt: new Date(Date.UTC(2026, 11, 11, 10, 18, 49)),
      runs: [
        {
          id: "352f63ba94d1c30e",
          cmd: "build",
          state: "running",
          pages: [1, 2, 3],
          pagesDone: [1],
          startedAt: new Date(Date.UTC(2026, 11, 11, 10, 18, 48, 940)),
          lastAt: new Date(Date.UTC(2026, 11, 11, 10, 18, 49)),
          endedAt: null,
          error: null,
        },
        {
          id: "352f63ba94d1c30e",
          cmd: "grid",
          state: "done",
          pages: [1, 2, 3],
          pagesDone: [1],
          startedAt: new Date(Date.UTC(2026, 11, 11, 10, 18, 48, 940)),
          lastAt: new Date(Date.UTC(2026, 11, 11, 10, 18, 49)),
          endedAt: new Date(Date.UTC(2026, 11, 11, 10, 19)),
          error: null,
        },
      ],
    });
  });

  it("reads a running run that named no pages, as document does", () => {
    expect(parseProgress(answer("running", run({ cmd: "document", pages: null, pagesDone: [] })))).toMatchObject({
      state: "running",
      cmd: "document",
      pages: null,
      pagesDone: [],
    });
  });

  it("reads a done run", () => {
    expect(parseProgress(answer("done", run({ cmd: "document", state: "done", endedAt: "2026-12-11T10:19:00.5Z", pages: null })))).toMatchObject({
      state: "done",
      cmd: "document",
      endedAt: new Date(Date.UTC(2026, 11, 11, 10, 19, 0, 500)),
    });
  });

  it("reads a failed run with its error", () => {
    expect(
      parseProgress(answer("failed", run({ cmd: "arrange apply", state: "failed", endedAt: "2026-12-11T10:20:00Z", error: "no outline.json" }))),
    ).toMatchObject({ state: "failed", cmd: "arrange apply", error: "no outline.json", endedAt: new Date(Date.UTC(2026, 11, 11, 10, 20)) });
  });

  it.each([
    ["not an object", "running"],
    ["no runs", { state: "running" }],
    ["none with runs", answer("none", run({}))],
    ["a state with no runs", answer("running")],
    ["a state the newest run doesn't have", answer("done", run({}))],
    ["a state it doesn't know", answer("paused", run({ state: "paused" }))],
    ["a run with no startedAt", answer("running", run({ startedAt: null }))],
    ["a run with no cmd", answer("running", run({ cmd: undefined }))],
    ["pages not a list", answer("running", run({ pages: 3 }))],
    ["a page null", answer("running", run({ pages: [1, null] }))],
    ["a page not an integer", answer("running", run({ pages: [1.5] }))],
    ["a page not a number", answer("running", run({ pages: ["1"] }))],
    ["a page past what JavaScript holds exactly", answer("running", run({ pages: [2 ** 53] }))],
    ["a running run with no pages field", answer("running", run({ pages: undefined }))],
    ["a failed run with no endedAt", answer("failed", run({ state: "failed", error: "boom" }))],
    ["pagesDone missing", answer("running", run({ pagesDone: undefined }))],
    ["a lastAt that is no date", answer("running", run({ lastAt: "soon" }))],
    ["a done run with no endedAt", answer("done", run({ state: "done" }))],
    ["a failed run with no error", answer("failed", run({ state: "failed", endedAt: "2026-12-11T10:20:00Z" }))],
  ])("refuses %s", (_, body) => {
    expect(parseProgress(body)).toBeUndefined();
  });
});

describe("readProgress", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  function respond(response: Response | Error) {
    const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() =>
      response instanceof Error ? Promise.reject(response) : Promise.resolve(response),
    );
    vi.stubGlobal("fetch", fetch);
    return fetch;
  }

  it("asks the relative URL api/documents/{id}/progress, so the request stays under the page's token", async () => {
    const fetch = respond(new Response(JSON.stringify(answer("none"))));
    const signal = new AbortController().signal;
    expect(await readProgress(7, signal)).toEqual({ ok: true, progress: { state: "none", runs: [] } });
    expect(fetch).toHaveBeenCalledWith("api/documents/7/progress", { signal });
  });

  it.each([
    ["unreachable", new TypeError("Failed to fetch")],
    ["refused", new Response("refused", { status: 403 })],
    ["missing", new Response("there is no such document", { status: 404 })],
    ["server", new Response("no", { status: 500 })],
    ["malformed", new Response("not json")],
    ["malformed", new Response('{"state":"done","runs":[]}')],
  ] as const)("returns %s", async (failure, response) => {
    respond(response);
    expect(await readProgress(1, new AbortController().signal)).toEqual({ ok: false, failure });
  });

  /** A 200 whose body fails with error once it is read. */
  function bodyFailing(error: Error) {
    return new Response(
      new ReadableStream({
        pull(controller) {
          controller.error(error);
        },
      }),
    );
  }

  it("returns unreachable when the connection breaks while the body arrives", async () => {
    respond(bodyFailing(new TypeError("terminated")));
    expect(await readProgress(1, new AbortController().signal)).toEqual({ ok: false, failure: "unreachable" });
  });

  it("throws a failure it doesn't know while the body arrives", async () => {
    respond(bodyFailing(new RangeError("odd")));
    await expect(readProgress(1, new AbortController().signal)).rejects.toThrow("odd");
  });

  it("throws when aborted while the body arrives, rather than calling it unreachable", async () => {
    const controller = new AbortController();
    vi.stubGlobal("fetch", () =>
      Promise.resolve(
        new Response(
          new ReadableStream({
            pull(stream) {
              controller.abort();
              stream.error(new TypeError("aborted"));
            },
          }),
        ),
      ),
    );
    await expect(readProgress(1, controller.signal)).rejects.toThrow("aborted");
  });

  it("throws on a failure it doesn't know", async () => {
    respond(new RangeError("odd"));
    await expect(readProgress(1, new AbortController().signal)).rejects.toThrow("odd");
  });

  it("throws once aborted, rather than calling it unreachable", async () => {
    const controller = new AbortController();
    controller.abort();
    respond(new TypeError("aborted"));
    await expect(readProgress(1, controller.signal)).rejects.toThrow("aborted");
  });
});
