// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "@/App";

const document = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", createdAt: "2026-12-12T10:00:00Z" };
const summary = { hidden: false, chartOnly: false, built: true, unreadable: false };
const doubt = { areas: [], within: null, options: null, write: null, choices: ["accept"], note: null };
const answers: Record<string, [number, unknown]> = {
  "api/documents": [200, { documents: [] }],
  "api/documents/7": [
    200,
    {
      document,
      pages: [
        { ...summary, n: 1, name: "Data", doubts: 1 },
        { ...summary, n: 2, name: "Secret", hidden: true, built: false, doubts: null },
        { ...summary, n: 3, name: null, chartOnly: true, doubts: 1 },
        { ...summary, n: 4, name: "Busy", unreadable: true, doubts: null },
      ],
    },
  ],
  "api/documents/7/progress": [200, { state: "none", running: 0, done: 0, failed: 0, skippedLines: 0, runs: [] }],
  "api/documents/7/pages/1": [
    200,
    {
      n: 1,
      built: true,
      chartOnly: false,
      picture: true,
      linesKept: true,
      size: [100, 50],
      areas: [
        { n: 1, kind: "title", label: "見出し", box: [10, 5, 80, 10], pageMdLines: [1, 1] },
        { n: 2, kind: "flow", label: "業務フロー", box: [10, 20, 40, 25], pageMdLines: [3, 4] },
      ],
      doubts: [{ ...doubt, id: "flow-2-n2", what: "どれが箱の名前ですか", within: 2 }],
      pageMdLinesInNoArea: [],
      markdown: "# 業務フロー\n\nline 3\nline 4\nline 5\n",
    },
  ],
  "api/documents/7/pages/2": [
    200,
    { n: 2, built: false, chartOnly: false, picture: false, linesKept: false, size: null, areas: null, doubts: null, pageMdLinesInNoArea: null, markdown: null },
  ],
  "api/documents/7/pages/3": [
    200,
    {
      n: 3,
      built: true,
      chartOnly: true,
      picture: false,
      linesKept: false,
      size: null,
      areas: null,
      doubts: [{ ...doubt, id: "charts", what: "グラフを絵にできなかった" }],
      pageMdLinesInNoArea: null,
      markdown: "（グラフだけのシート）\n",
    },
  ],
  "api/documents/7/pages/4": [500, "the page could not be read from the WORK folder; if build is running, ask again"],
};

/** Stands in for scrollIntoView, which jsdom lacks. */
const scrolled = vi.fn();

beforeEach(() => {
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const { signal } = init;
    return new Promise<Response>((resolve, reject) => {
      setTimeout(() => {
        const [status, body] = answers[url] ?? [404, "there is no such page"];
        if (signal?.aborted === true) reject(new DOMException("aborted", "AbortError"));
        else resolve(new Response(typeof body === "string" ? body : JSON.stringify(body), { status }));
      }, 0);
    });
  });
  scrolled.mockClear();
  Element.prototype.scrollIntoView = scrolled;
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

function open(url: string) {
  window.history.replaceState(null, "", url);
  render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

/** Loads the page's picture as a picture width by height pixels. */
function loadPicture(width: number, height: number) {
  const picture = screen.getByRole<HTMLImageElement>("img", { name: "The page" });
  Object.defineProperty(picture, "naturalWidth", { value: width });
  Object.defineProperty(picture, "naturalHeight", { value: height });
  fireEvent.load(picture);
}

it("shows the document's pages, and the page's picture with a frame on each area", async () => {
  open("/TOKEN/documents/7?page=1");
  expect(await screen.findByRole("heading", { name: "book.xlsx" })).toBeDefined();
  const pages = within(screen.getByRole("navigation", { name: "Pages" }));
  expect(pages.getAllByRole("link").map((link) => [link.textContent, link.getAttribute("href")])).toEqual([
    ["1Data1", "/TOKEN/documents/7?page=1"],
    ["2Secrethidden · not built", "/TOKEN/documents/7?page=2"],
    ["3Page 3chart only1", "/TOKEN/documents/7?page=3"],
    ["4Busybeing written", "/TOKEN/documents/7?page=4"],
  ]);
  expect(pages.getByRole("link", { current: "page" }).textContent).toContain("Data");

  expect(await screen.findByRole("img", { name: "The page" })).toBeDefined();
  expect(screen.getByRole("img", { name: "The page" }).getAttribute("src")).toBe("api/documents/7/pages/1/picture");
  expect(screen.queryByRole("button", { name: /^Area/ })).toBeNull();
  loadPicture(200, 100);
  const flow = screen.getByRole("button", { name: "Area 2, flow: 業務フロー, doubted" });
  expect(flow.textContent).toBe("2 flow ?");
  expect(screen.getByRole("button", { name: "Area 1, title: 見出し" }).textContent).toBe("1 title");
  // The flow box [10, 20, 40, 25] on a page 100 x 50, at 2 pixels to a unit on a picture 200 x 100.
  const frame = flow.parentElement;
  expect([frame?.style.left, frame?.style.top, frame?.style.width, frame?.style.height]).toEqual(["10%", "40%", "40%", "50%"]);
});

it("marks the lines of page.md an area wrote when the area is selected, and shows them as they read", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  const markdown = within(screen.getByRole("region", { name: "Markdown" }));
  expect(markdown.getByText("line 3").closest("li")?.getAttribute("aria-current")).toBeNull();

  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  expect(screen.getByRole("button", { name: /^Area 2/ }).getAttribute("aria-pressed")).toBe("true");
  expect(markdown.getByText("Area 2: lines 3–4")).toBeDefined();
  expect(["line 3", "line 4", "line 5"].map((line) => markdown.getByText(line).closest("li")?.getAttribute("aria-current"))).toEqual(["true", "true", null]);
  expect(scrolled).toHaveBeenCalled();

  fireEvent.click(markdown.getByRole("button", { name: "Preview" }));
  expect(markdown.getByRole("heading", { name: "業務フロー" })).toBeDefined();
});

it("lists the page's doubts with the areas they are about, to read", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  fireEvent.click(screen.getByRole("tab", { name: /^Doubts\s?1$/ }));
  expect(screen.getByText("どれが箱の名前ですか")).toBeDefined();
  expect(screen.getByText("Area 2")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Area 2" })).toBeNull();
});

it("names the page and counts its areas and doubts over it", async () => {
  open("/TOKEN/documents/7?page=1");
  const page = within(screen.getByRole("region", { name: "Page" }));
  expect(page.getByText("Loading the page…")).toBeDefined();
  expect(await page.findByRole("heading", { name: "Data" })).toBeDefined();
  expect(await page.findByText("2 areas")).toBeDefined();
  expect(page.getByText("1 doubt")).toBeDefined();
});

it("clears the selection on moving to another page, and keeps it cleared on coming back", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const markdown = () => within(screen.getByRole("region", { name: "Markdown" }));
  expect(markdown().getByText("Area 2: lines 3–4")).toBeDefined();
  fireEvent.click(screen.getByRole("link", { name: /Secret/ }));
  await screen.findByText(/This page isn't built yet/);
  fireEvent.click(screen.getByRole("link", { name: /Data/ }));
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  expect(markdown().queryByText(/Area 2: lines/)).toBeNull();
  expect(screen.getByRole("button", { name: /^Area 2/ }).getAttribute("aria-pressed")).toBe("false");
});

it.each([
  [2, /This page isn't built yet/],
  [3, /This sheet is a chart and nothing else/],
  [4, /If build is running, wait for it, then reload/],
  [9, /This document has no such page/],
])("says why page %i has no picture to show", async (page, message) => {
  open(`/TOKEN/documents/7?page=${String(page)}`);
  expect(await screen.findByText(message)).toBeDefined();
  expect(screen.queryByRole("img", { name: "The page" })).toBeNull();
});

it("shows a chart-only sheet's Markdown and doubt", async () => {
  open("/TOKEN/documents/7?page=3");
  expect(await screen.findByText("（グラフだけのシート）")).toBeDefined();
  fireEvent.click(screen.getByRole("tab", { name: /^Doubts\s?1$/ }));
  expect(screen.getByText("グラフを絵にできなかった")).toBeDefined();
});

it("moves to another page from the list, and back to the documents from the header", async () => {
  open("/TOKEN/documents/7?page=1");
  fireEvent.click(await screen.findByRole("link", { name: /Secret/ }));
  expect(window.location.search).toBe("?page=2");
  expect(await screen.findByText(/This page isn't built yet/)).toBeDefined();

  fireEvent.click(screen.getByRole("link", { name: "← Documents" }));
  expect(window.location.pathname).toBe("/TOKEN/");
  expect(await screen.findByText("No documents yet.")).toBeDefined();
});

it("says so when the app has no such document", async () => {
  open("/TOKEN/documents/8?page=1");
  expect(await screen.findByText("The app has no such document. Go back to the list.")).toBeDefined();
});
