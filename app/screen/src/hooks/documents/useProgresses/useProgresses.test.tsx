// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ErrorBoundary } from "@/components/ui/ErrorBoundary";
import { DocumentProgress } from "@/components/documents/DocumentProgress";
import { useProgresses } from "./useProgresses";

/** Each document of ids where it stands, as the list shows it. */
function Probe({ ids }: { ids: number[] }) {
  const states = useProgresses(ids);
  return ids.map((id) => <DocumentProgress key={id} state={states.get(id) ?? { status: "loading" }} />);
}

const notStarted = { state: "none", pages: 0, written: 0, drafts: 0, waiting: 0, questions: 0, handed: false };
const writing = { ...notStarted, state: "writing", pages: 3, written: 1 };

/** What the app answers next, and the URLs asked so far. */
let next: { body: unknown; status: number };
let asked: string[];

beforeEach(() => {
  vi.useFakeTimers();
  asked = [];
  next = { body: notStarted, status: 200 };
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    asked.push(url);
    const { signal } = init;
    const { body, status } = next;
    // Answered a turn later, as fetch is, so a request aborted on the way is rejected as fetch rejects it.
    return Promise.resolve().then(() => {
      if (signal?.aborted === true) throw new DOMException("aborted", "AbortError");
      return new Response(typeof body === "string" ? body : JSON.stringify(body), { status });
    });
  });
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.useRealTimers();
});

function answer(body: unknown, status = 200) {
  next = { body, status };
}

/** Lets time pass by ms, and the answers due by then arrive and render. */
async function wait(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

function show(id = 1) {
  return render(
    <StrictMode>
      <Probe ids={[id]} />
    </StrictMode>,
  );
}

it("says it is checking until the first answer", async () => {
  show();
  expect(screen.getByText("Checking…")).toBeDefined();
  await wait(0);
  expect(screen.queryByText("Checking…")).toBeNull();
});

it("asks for the progress of its own document", async () => {
  show(7);
  await wait(0);
  expect(asked.at(-1)).toBe("api/documents/7/progress");
});

it("says a document not opened yet is not started", async () => {
  show();
  await wait(0);
  expect(screen.getByText("Not started")).toBeDefined();
});

it("reads the progress again two seconds after each answer, and shows what changed", async () => {
  show();
  await wait(0);
  expect(screen.getByText("Not started")).toBeDefined();
  const first = asked.length;

  answer(writing);
  await wait(1999);
  expect(asked).toHaveLength(first);
  expect(screen.getByText("Not started")).toBeDefined();
  await wait(1);
  expect(asked).toHaveLength(first + 1);
  expect(screen.getByText("Written 1/3")).toBeDefined();

  answer({ ...writing, written: 2 });
  await wait(2000);
  expect(screen.getByText("Written 2/3")).toBeDefined();

  answer({ ...writing, state: "written", written: 3 });
  await wait(2000);
  expect(screen.getByText("Written")).toBeDefined();
});

it("asks again only once the answer before has come", async () => {
  // The answer takes longer than the interval.
  vi.stubGlobal("fetch", (url: string) => {
    asked.push(url);
    return new Promise<Response>((resolve) => {
      setTimeout(() => {
        resolve(new Response(JSON.stringify(notStarted)));
      }, 5000);
    });
  });
  show();
  await wait(0);
  const first = asked.length;
  await wait(4000);
  expect(asked).toHaveLength(first);
});

it("says why the progress can't be had, and shows it again once it can", async () => {
  answer("the document's progress could not be read from the database", 500);
  show();
  await wait(0);
  const message = screen.getByText("Progress unknown: the app couldn't read its database or the document's WORK folder. Its terminal says why.");
  expect(message.classList.contains("text-error")).toBe(true);

  answer(writing);
  await wait(2000);
  expect(screen.getByText("Written 1/3")).toBeDefined();
  expect(screen.queryByText(/^Progress unknown/)).toBeNull();
});

it.each([
  [403, "Progress unknown: the app refused this page. Open the URL docslice-app printed when it started."],
  [404, "Progress unknown: the app no longer has this document. Reload."],
  [200, "Progress unknown: the app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app."],
])("tells the person what to do when the app answers %i to it", async (status, message) => {
  answer(status === 200 ? "not json" : "no", status);
  show();
  await wait(0);
  expect(screen.getByText(message)).toBeDefined();
});

it("stops reading once it is off screen", async () => {
  const { unmount } = show();
  await wait(0);
  unmount();
  const before = asked.length;
  await wait(10000);
  expect(asked).toHaveLength(before);
});

it("says the app can't be reached when the request fails", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("Failed to fetch")));
  show();
  await wait(0);
  expect(screen.getByText("Progress unknown: the app can't be reached. Check that docslice-app is still running.")).toBeDefined();
});

it("gives up on an answer that doesn't come in ten seconds, says the app can't be reached, and reads again", async () => {
  answer(writing);
  show();
  await wait(0);
  expect(screen.getByText("Written 1/3")).toBeDefined();
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    asked.push(url);
    return new Promise<Response>((_, reject) => {
      init.signal?.addEventListener("abort", () => {
        reject(new DOMException("aborted", "AbortError"));
      });
    });
  });
  await wait(2000);
  const stuck = asked.length;
  await wait(9999);
  expect(screen.getByText("Written 1/3")).toBeDefined();
  await wait(1);
  expect(screen.getByText("Progress unknown: the app can't be reached. Check that docslice-app is still running.")).toBeDefined();
  expect(asked).toHaveLength(stuck);
  await wait(2000);
  expect(asked).toHaveLength(stuck + 1);
});

it("reads no more once off screen, even when an answer comes after", async () => {
  vi.stubGlobal("fetch", (url: string) => {
    asked.push(url);
    return new Promise<Response>((resolve) => {
      setTimeout(() => {
        resolve(new Response(JSON.stringify(notStarted)));
      }, 1000);
    });
  });
  const { unmount } = show();
  unmount();
  const before = asked.length;
  await wait(10000);
  expect(asked).toHaveLength(before);
});

it("reads the new document's progress when its id changes", async () => {
  const { rerender } = show(1);
  await wait(0);
  rerender(
    <StrictMode>
      <Probe ids={[2]} />
    </StrictMode>,
  );
  await wait(0);
  expect(asked.at(-1)).toBe("api/documents/2/progress");
  await wait(2000);
  expect(asked.at(-1)).toBe("api/documents/2/progress");
});

it("lets the error boundary show a failure readProgress does not return", async () => {
  vi.spyOn(console, "error").mockImplementation(() => undefined);
  vi.stubGlobal("fetch", () => Promise.reject(new RangeError("odd")));
  render(
    <ErrorBoundary>
      <Probe ids={[1]} />
    </ErrorBoundary>,
  );
  await wait(0);
  expect(screen.getByText(/^Something went wrong on this page/)).toBeDefined();
});

it("cancels the read that is out once off screen", () => {
  const signals: AbortSignal[] = [];
  vi.stubGlobal("fetch", (_url: string, init: RequestInit) => {
    if (init.signal !== null && init.signal !== undefined) signals.push(init.signal);
    return new Promise<Response>(() => undefined);
  });
  const { unmount } = show();
  const last = signals.at(-1);
  if (last === undefined) throw new Error("expected a read to be out");
  expect(last.aborted).toBe(false);
  unmount();
  expect(last.aborted).toBe(true);
});

it("reads no more once off screen, when a given-up read's failure arrives after", async () => {
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    asked.push(url);
    return new Promise<Response>((_, reject) => {
      init.signal?.addEventListener("abort", () => {
        setTimeout(() => {
          reject(new DOMException("aborted", "AbortError"));
        }, 500);
      });
    });
  });
  const { unmount } = show();
  await wait(10000);
  unmount();
  const before = asked.length;
  await wait(30000);
  expect(asked).toHaveLength(before);
});

it("reads every document's progress together, and tells each its own", async () => {
  vi.stubGlobal("fetch", (url: string) => {
    asked.push(url);
    const body = url === "api/documents/2/progress" ? writing : url === "api/documents/3/progress" ? "no" : notStarted;
    return Promise.resolve(new Response(typeof body === "string" ? body : JSON.stringify(body), { status: body === "no" ? 404 : 200 }));
  });
  render(<Probe ids={[1, 2, 3]} />);
  await wait(0);
  expect(asked).toEqual(["api/documents/1/progress", "api/documents/2/progress", "api/documents/3/progress"]);
  expect(screen.getByText("Not started")).toBeDefined();
  expect(screen.getByText("Written 1/3")).toBeDefined();
  expect(screen.getByText("Progress unknown: the app no longer has this document. Reload.")).toBeDefined();
  await wait(2000);
  expect(asked).toHaveLength(6);
});
