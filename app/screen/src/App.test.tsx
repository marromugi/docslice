// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const notStarted = JSON.stringify({ state: "none", running: 0, done: 0, failed: 0, skippedLines: 0, runs: [] });

/** Answers api/documents with body and each document's progress as not started, and rejects a request aborted before
 * it is answered, as fetch does. */
function serve(body: string, status = 200) {
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const { signal } = init;
    return new Promise<Response>((resolve, reject) => {
      setTimeout(() => {
        if (signal?.aborted === true) reject(new DOMException("aborted", "AbortError"));
        else if (url === "api/documents") resolve(new Response(body, { status }));
        else resolve(new Response(notStarted));
      }, 0);
    });
  });
}

function renderApp() {
  render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

it("says it is loading, then that there are no documents", async () => {
  serve('{"documents":[]}');
  renderApp();
  expect(screen.getByText("Loading…")).toBeDefined();
  expect(await screen.findByText("No documents yet.")).toBeDefined();
  expect(screen.queryByText("Loading…")).toBeNull();
});

it("lists each document with the line that slices it in Claude Code", async () => {
  serve(
    JSON.stringify({
      documents: [
        { id: 2, name: "deck.pptx", file: "/d/2/deck.pptx", work: "/d/2/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" },
        { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, createdAt: "2026-12-10T08:00:00Z" },
      ],
    }),
  );
  renderApp();
  expect(await screen.findByText("deck.pptx")).toBeDefined();
  expect(screen.getByRole("link", { name: "deck.pptx" }).getAttribute("href")).toBe("/documents/2?page=1");
  expect(screen.queryByText(/docslice:slice/)).toBeNull();
  expect(screen.getAllByRole("button", { name: "Copy" }).map((b) => b.getAttribute("title"))).toEqual([
    "/docslice:slice /d/2/deck.pptx /d/2/work",
    "/docslice:slice /d/1/book.xlsx /d/1/work",
  ]);
  expect(screen.getByText("book.xlsx")).toBeDefined();
  expect(screen.getAllByText(/^Added /)).toHaveLength(2);
  expect(screen.queryByRole("columnheader", { name: "Added" })).toBeNull();
  expect(screen.getAllByRole("row")).toHaveLength(3);
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("starts each name with the picture of its kind, read from the file or, with no copy, the name", async () => {
  serve(
    JSON.stringify({
      documents: [
        { id: 3, name: "deck.xlsx", file: "/d/3/deck.pptx", work: "/d/3/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" },
        { id: 2, name: "old.xlsx", file: "", work: "/w/old", folder: "", kept: true, createdAt: "2026-12-10T08:00:00Z" },
        { id: 1, name: "notes.txt", file: "", work: "/w/notes", folder: "", kept: true, createdAt: "2026-12-09T08:00:00Z" },
      ],
    }),
  );
  renderApp();
  await screen.findByText("deck.xlsx");
  const firstCells = screen.getAllByRole("row").slice(1).map((row) => row.querySelector("td"));
  const label = (node: ChildNode | null | undefined) => (node instanceof Element ? node.getAttribute("aria-label") : null);
  expect(firstCells.map((cell) => [label(cell?.firstElementChild?.firstChild), cell?.querySelector("a")?.textContent])).toEqual([
    ["Slides (.pptx)", "deck.xlsx"],
    ["Spreadsheet (.xlsx)", "old.xlsx"],
    ["Other file", "notes.txt"],
  ]);
});

it("tells the person what to do when the app refuses the page", async () => {
  serve("refused", 403);
  renderApp();
  expect(await screen.findByText(/Open the URL docslice-app printed/)).toBeDefined();
});

it("says to add again a document the app holds no copy of", async () => {
  serve(JSON.stringify({ documents: [{ id: 1, name: "old.xlsx", file: "", work: "/w/old", folder: "", kept: true, createdAt: "2026-12-10T08:00:00Z" }] }));
  renderApp();
  expect(await screen.findByText("No copy of the file: add it again.")).toBeDefined();
  expect(screen.queryByText(/docslice:slice/)).toBeNull();
});

it("lists the document added once the upload is done", async () => {
  const added = { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" };
  let listed: unknown[] = [];
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      listed = [added];
      return Promise.resolve(new Response(JSON.stringify({ document: added }), { status: 201 }));
    }
    if (url !== "api/documents") return Promise.resolve(new Response(notStarted));
    return Promise.resolve(new Response(JSON.stringify({ documents: listed })));
  });
  renderApp();
  expect(await screen.findByText("No documents yet.")).toBeDefined();
  const chooser = screen.getByLabelText("choose one");
  fireEvent.change(chooser, { target: { files: [new File(["PK"], "book.xlsx")] } });
  expect(await screen.findByTitle("/docslice:slice /d/1/book.xlsx /d/1/work")).toBeDefined();
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("shows the answer to the last list asked, not an earlier one that arrives late", async () => {
  const answers: ((r: Response) => void)[] = [];
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      const added = { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" };
      return Promise.resolve(new Response(JSON.stringify({ document: added }), { status: 201 }));
    }
    if (url !== "api/documents") return Promise.resolve(new Response(notStarted));
    return new Promise<Response>((resolve) => answers.push(resolve));
  });
  renderApp();
  fireEvent.change(screen.getByLabelText("choose one"), { target: { files: [new File(["PK"], "book.xlsx")] } });
  await screen.findByText(/^Added book\.xlsx/);
  // Strict Mode asked twice on mount; the upload asked once more.
  const reloaded = answers.at(-1);
  const first = answers.at(-2);
  if (reloaded === undefined || first === undefined) throw new Error(`expected two list requests, got ${String(answers.length)}`);
  reloaded(new Response(JSON.stringify({ documents: [{ id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" }] })));
  expect(await screen.findByTitle("/docslice:slice /d/1/book.xlsx /d/1/work")).toBeDefined();
  first(new Response('{"documents":[]}'));
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("shows each document's progress in its row", async () => {
  vi.stubGlobal("fetch", (url: string) => {
    if (url === "api/documents") {
      return Promise.resolve(
        new Response(
          JSON.stringify({
            documents: [
              { id: 2, name: "deck.pptx", file: "/d/2/deck.pptx", work: "/d/2/work", folder: "", kept: true, createdAt: "2026-12-11T08:00:00Z" },
              { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, createdAt: "2026-12-10T08:00:00Z" },
            ],
          }),
        ),
      );
    }
    const runs =
      url === "api/documents/1/progress"
        ? [{ run: "a", cmd: "grid", state: "done", startedAt: "2026-12-10T09:00:00Z", lastAt: "2026-12-10T09:00:01Z", endedAt: "2026-12-10T09:00:01Z", error: null, pages: [1], pagesDone: [1] }]
        : [];
    return Promise.resolve(new Response(JSON.stringify({ state: runs.length === 0 ? "none" : "done", running: 0, done: runs.length, failed: 0, skippedLines: 0, runs })));
  });
  renderApp();
  expect(await screen.findByText("Done: grid")).toBeDefined();
  const [, deck, book] = screen.getAllByRole("row");
  expect(deck?.textContent).toContain("Not started");
  expect(book?.textContent).toContain("Done: grid");
  expect(screen.getByRole("columnheader", { name: "Progress" })).toBeDefined();
});
