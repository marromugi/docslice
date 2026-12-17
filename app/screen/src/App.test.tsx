// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";

/** The table's rows of documents, leaving out its header. */
const documentRows = () => screen.getAllByRole("row").filter((r) => r.querySelector("td") !== null);

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const notStarted = JSON.stringify({ state: "none", pages: 0, written: 0, drafts: 0, waiting: 0, questions: 0, handed: false });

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

it("says a document whose slicing is handed to herdr was sent there, with no line to copy, until it is not", async () => {
  let handed = true;
  vi.stubGlobal("fetch", (url: string) => {
    if (url === "api/documents") {
      return Promise.resolve(
        Response.json({
          documents: [
            { id: 2, name: "deck.pptx", file: "/d/2/deck.pptx", work: "/d/2/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" },
            { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" },
          ],
        }),
      );
    }
    return Promise.resolve(new Response(url === "api/documents/2/progress" ? JSON.stringify({ ...JSON.parse(notStarted), handed }) : notStarted));
  });
  renderApp();
  const deck = () => documentRows()[0];
  await waitFor(() => {
    expect(deck()?.textContent).toContain("Sent to herdr.");
  });
  expect(within(deck() ?? document.body).queryByRole("button", { name: "Copy" })).toBeNull();
  expect(within(documentRows()[1] ?? document.body).getByRole("button", { name: "Copy" }).getAttribute("title")).toBe("/docslice:slice /d/1/book.xlsx /d/1/work");
  handed = false;
  expect((await within(deck() ?? document.body).findByRole("button", { name: "Copy" }, { timeout: 3000 })).getAttribute("title")).toBe("/docslice:slice /d/2/deck.pptx /d/2/work");
  expect(deck()?.textContent).not.toContain("Sent to herdr.");
});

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
        { id: 2, name: "deck.pptx", file: "/d/2/deck.pptx", work: "/d/2/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" },
        { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" },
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
  expect(documentRows()).toHaveLength(2);
  expect(screen.queryByText("No documents yet.")).toBeNull();
});

it("starts each name with the picture of its kind, read from the file or, with no copy, the name", async () => {
  serve(
    JSON.stringify({
      documents: [
        { id: 3, name: "deck.xlsx", file: "/d/3/deck.pptx", work: "/d/3/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" },
        { id: 2, name: "old.xlsx", file: "", work: "/w/old", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" },
        { id: 1, name: "notes.txt", file: "", work: "/w/notes", folder: "", kept: true, reviewed: false, createdAt: "2026-12-09T08:00:00Z" },
      ],
    }),
  );
  renderApp();
  await screen.findByText("deck.xlsx");
  const firstCells = documentRows().map((row) => row.querySelector("td"));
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
  serve(JSON.stringify({ documents: [{ id: 1, name: "old.xlsx", file: "", work: "/w/old", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" }] }));
  renderApp();
  expect(await screen.findByText("No copy of the file: add it again.")).toBeDefined();
  expect(screen.queryByText(/docslice:slice/)).toBeNull();
});

it("lists the document added once the upload is done", async () => {
  const added = { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" };
  let listed: unknown[] = [];
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      listed = [added];
      return Promise.resolve(new Response(JSON.stringify({ document: added, queued: false }), { status: 201 }));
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
      const added = { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" };
      return Promise.resolve(new Response(JSON.stringify({ document: added, queued: false }), { status: 201 }));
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
  reloaded(new Response(JSON.stringify({ documents: [{ id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" }] })));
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
              { id: 2, name: "deck.pptx", file: "/d/2/deck.pptx", work: "/d/2/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" },
              { id: 1, name: "book.xlsx", file: "/d/1/book.xlsx", work: "/d/1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" },
            ],
          }),
        ),
      );
    }
    return Promise.resolve(new Response(url === "api/documents/1/progress" ? JSON.stringify({ ...JSON.parse(notStarted), state: "writing", pages: 3, written: 1 }) : notStarted));
  });
  renderApp();
  expect(await screen.findByText("Written 1/3")).toBeDefined();
  expect(screen.getByRole("link", { name: "book.xlsx" }).closest("tr")?.textContent).toContain("Written 1/3");
  fireEvent.click(screen.getByRole("tab", { name: /^Not started/ }));
  expect(screen.getByRole("link", { name: "deck.pptx" }).closest("tr")?.textContent).toContain("Not started");
  expect(screen.getByRole("columnheader", { name: "Progress" })).toBeDefined();
});

it("puts the documents under a tab for each status, what waits for the person first, each with how many it holds", async () => {
  const progress = (p: object) => JSON.stringify({ ...JSON.parse(notStarted), state: "written", pages: 1, written: 1, ...p });
  const docs = [
    { id: 6, name: "new.xlsx", reviewed: false, progress: notStarted },
    { id: 5, name: "done.xlsx", reviewed: true, progress: progress({}) },
    { id: 4, name: "fresh.xlsx", reviewed: false, progress: progress({}) },
    { id: 3, name: "asked.xlsx", reviewed: false, progress: progress({ questions: 1 }) },
    { id: 2, name: "sent.xlsx", reviewed: true, progress: progress({ waiting: 1 }) },
    { id: 1, name: "drafted.xlsx", reviewed: false, progress: progress({ drafts: 1 }) },
  ];
  vi.stubGlobal("fetch", (url: string) => {
    if (url === "api/documents") {
      return Promise.resolve(
        Response.json({ documents: docs.map(({ id, name, reviewed }) => ({ id, name, file: `/d/${name}`, work: `/w/${name}`, folder: "", kept: true, reviewed, createdAt: "2026-12-10T08:00:00Z" })) }),
      );
    }
    return Promise.resolve(new Response(docs.find((d) => url === `api/documents/${String(d.id)}/progress`)?.progress ?? "", { status: 200 }));
  });
  renderApp();
  await screen.findByRole("tab", { name: "Questions for you1" });
  expect(screen.getAllByRole("tab").map((t) => t.textContent)).toEqual(["Questions for you1", "To review2", "With Claude1", "Not started1", "Reviewed1"]);
  const names = () => documentRows().map((r) => within(r).getAllByRole("link")[0]?.textContent);
  expect(screen.getByRole("tab", { selected: true }).textContent).toBe("Questions for you1");
  expect(names()).toEqual(["asked.xlsx"]);
  fireEvent.click(screen.getByRole("tab", { name: /^To review/ }));
  expect(names()).toEqual(["fresh.xlsx", "drafted.xlsx"]);
  expect(screen.getByRole("tabpanel", { name: /^To review/ })).toBeDefined();
  fireEvent.click(screen.getByRole("tab", { name: /^Reviewed/ }));
  expect(names()).toEqual(["done.xlsx"]);
});

it("keeps a tab for a status no document has, and starts on the first tab with one", async () => {
  vi.stubGlobal("fetch", (url: string) => {
    if (url === "api/documents") {
      return Promise.resolve(
        Response.json({ documents: [{ id: 1, name: "new.xlsx", file: "/d/new.xlsx", work: "/w/new.xlsx", folder: "", kept: true, reviewed: false, createdAt: "2026-12-10T08:00:00Z" }] }),
      );
    }
    return Promise.resolve(new Response(notStarted));
  });
  renderApp();
  await screen.findByRole("tab", { name: "Not started1" });
  expect(screen.getAllByRole("tab").map((t) => t.textContent)).toEqual(["Questions for you0", "To review0", "With Claude0", "Not started1", "Reviewed0"]);
  expect(screen.getByRole("tab", { selected: true }).textContent).toBe("Not started1");
  fireEvent.click(screen.getByRole("tab", { name: "Reviewed0" }));
  expect(screen.getByRole("tabpanel").textContent).toContain("No documents here.");
});
