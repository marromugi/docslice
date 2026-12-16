// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "@/App";
import areaKindSteps from "../../../../../server/internal/server/testdata/area-kind.json";
import pageWords from "../../../../../server/internal/server/testdata/page-words.json";
import sentAgain from "../../../../../server/internal/server/testdata/sent-again.json";

const document = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "", createdAt: "2026-12-12T10:00:00Z" };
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
        { n: 1, kind: "title", label: "見出し", box: [10, 5, 80, 10], pageMdLines: [1, 1], flow: false, omitted: false },
        { n: 2, kind: "flow", label: "業務フロー", box: [10, 20, 40, 25], pageMdLines: [3, 4], flow: false, omitted: false },
      ],
      doubts: [
        {
          ...doubt,
          id: "flow-2-n2",
          what: "どれが箱の名前ですか",
          within: 2,
          choices: ["accept", "set", "all"],
          options: [
            { says: "いまのまま", value: "name=2" },
            { says: "線 B", value: "B=2" },
          ],
        },
      ],
      pageMdLinesInNoArea: [],
      markdown: "# 業務フロー\n\nline 3\nline 4\nline 5\n\n![図](area_2.png)\n",
      markdownMark: "built-1",
      handEdited: false,
    },
  ],
  "api/documents/7/pages/2": [
    200,
    { n: 2, built: false, chartOnly: false, picture: false, linesKept: false, size: null, areas: null, doubts: null, pageMdLinesInNoArea: null, markdown: null, markdownMark: null, handEdited: false },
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
      markdown: "（グラフだけのシート）\n\n![グラフ](chart.png)\n",
      markdownMark: "built-3",
      handEdited: false,
    },
  ],
  "api/documents/7/pages/4": [500, "the page could not be read from the WORK folder; if build is running, ask again"],
};

const page1: [number, unknown] = answers["api/documents/7/pages/1"] ?? [404, null];
const book: [number, unknown] = answers["api/documents/7"] ?? [404, null];

/** Has the document be slides, until the test ends. */
function readSlides() {
  const deck = { ...document, name: "deck.pptx", file: "/d/deck.pptx" };
  answers["api/documents/7"] = [200, { document: deck, pages: [{ ...summary, n: 1, name: null, doubts: 1 }] }];
}

/** Page 1 as build reports it once it read boxes and lines from the flow in area 2, until the test ends. */
function readFlow() {
  const [status, page] = page1;
  const { areas } = page as { areas: { n: number }[] };
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), areas: areas.map((area) => (area.n === 2 ? { ...area, flow: true } : area)) }];
}

/** Areas 1 and 2 of page 1, as a box linked to them keeps them. */
const area1 = { kind: "title", box: [10, 5, 80, 10] };
const area2 = { kind: "flow", box: [10, 20, 40, 25] };

type Kept = { id: number; target: string; reply: Record<string, unknown>; updatedAt: string; sent: { n: number; at: string } | null };

/** The app's feedback routes for document 7, as PR #80 says they answer: what the draft holds, and what was asked. */
const feedback = {
  kept: [] as Kept[],
  sends: [] as { n: number; at: string; file: string; line: string }[],
  next: 1,
  /** What the app says when it refuses to save, or to send; null to do it. */
  refuseSave: null as string | null,
  refuseSend: null as string | null,
  refuseRead: false,
  asked: [] as { method: string; url: string; body: unknown }[],
};

function targetOf(reply: Record<string, unknown>): string {
  const page = `p${String(reply.page)}`;
  if (reply.boxes !== undefined) return `${page} areas`;
  if (reply.flow !== undefined) return `${page} flow ${JSON.stringify(reply.flow)}`;
  return `${page} doubt ${String(reply.id)}`;
}

function answerFeedback(url: string, method: string, body: unknown): [number, unknown] {
  feedback.asked.push({ method, url, body });
  const draft = feedback.kept.filter((k) => k.sent === null);
  if (method === "GET" && feedback.refuseRead) return [500, "the disk is full"];
  if (method === "GET") return [200, { replies: feedback.kept, sends: feedback.sends }];
  if (method === "DELETE") {
    const id = Number(url.split("/").at(-1));
    if (!draft.some((k) => k.id === id)) return [404, "the draft has no such reply; a sent reply stays"];
    feedback.kept = feedback.kept.filter((k) => k.id !== id);
    return [204, null];
  }
  if (url.endsWith("/send")) {
    if (feedback.refuseSend !== null) return [409, feedback.refuseSend];
    if (draft.length === 0) return [409, "the draft is empty: there is nothing to send"];
    const send = { n: feedback.sends.length + 1, at: "2026-12-12T13:00:00Z", file: "/d/work/sent/replies-1.json", line: "/docslice:slice /d/book.xlsx /d/work 画面から送った指摘 /d/work/sent/replies-1.json を docslice answer --from で取り込む" };
    feedback.sends.push(send);
    for (const k of draft) k.sent = { n: send.n, at: send.at };
    return [201, { send, replies: draft }];
  }
  if (feedback.refuseSave !== null) return [400, feedback.refuseSave];
  const reply = body as Record<string, unknown>;
  const target = targetOf(reply);
  const there = draft.find((k) => k.target === target);
  if (there !== undefined) {
    there.reply = reply;
    return [200, { reply: there }];
  }
  const one: Kept = { id: feedback.next++, target, reply, updatedAt: "2026-12-12T12:00:00Z", sent: null };
  feedback.kept.push(one);
  return [201, { reply: one }];
}

/** Stands in for scrollIntoView, which jsdom lacks. */
const scrolled = vi.fn();

beforeEach(() => {
  Object.assign(feedback, { kept: [], sends: [], next: 1, refuseSave: null, refuseSend: null, refuseRead: false, asked: [] });
  vi.stubGlobal("fetch", (url: string, init: RequestInit | undefined) => {
    const signal = init?.signal;
    const method = init?.method ?? "GET";
    return new Promise<Response>((resolve, reject) => {
      setTimeout(() => {
        const [status, body] = url.startsWith("api/documents/7/feedback")
          ? answerFeedback(url, method, typeof init?.body === "string" ? JSON.parse(init.body) : undefined)
          : (answers[url] ?? [404, "there is no such page"]);
        if (signal?.aborted === true) reject(new DOMException("aborted", "AbortError"));
        else resolve(new Response(body === null ? null : typeof body === "string" ? body : JSON.stringify(body), { status }));
      }, 0);
    });
  });
  // jsdom has no showModal: the dialog only opens here, where a browser also lays it over the page.
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.setAttribute("open", "");
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    this.removeAttribute("open");
  };
  scrolled.mockClear();
  Element.prototype.scrollIntoView = scrolled;
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  window.history.replaceState(null, "", "/");
  answers["api/documents/7/pages/1"] = page1;
  answers["api/documents/7"] = book;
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

it("draws an area left out of the document dashed in omit's color, and says so on its tag", async () => {
  const [status, page] = page1;
  const { areas } = page as { areas: { n: number }[] };
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), areas: areas.map((area) => (area.n === 1 ? { ...area, omitted: true, pageMdLines: null } : area)) }];
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  const omitted = screen.getByRole("button", { name: "Area 1, title: 見出し, omitted" });
  expect(omitted.textContent).toBe("1 title omitted");
  expect(omitted.parentElement?.className).toContain("text-kind-omit");
  expect(omitted.parentElement?.querySelector("rect")?.getAttribute("stroke-dasharray")).toBe("6 4");
  const kept = screen.getByRole("button", { name: "Area 2, flow: 業務フロー, doubted" });
  expect(kept.parentElement?.className).toContain("text-kind-flow");
  expect(kept.parentElement?.querySelector("rect")?.getAttribute("stroke-dasharray")).toBeNull();
  fireEvent.click(omitted);
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 1" }).value).toBe("omit");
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

/** Answers edits of page 1 with answer, given what was sent, and everything else as before. */
function answerEdits(answer: (sent: { markdown: string; was: string }) => Promise<Response>) {
  const before = fetch;
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) =>
    url === "api/documents/7/pages/1/markdown" && init?.method === "PUT" && typeof init.body === "string" ? answer(JSON.parse(init.body) as { markdown: string; was: string }) : before(url, init),
  );
}

it("saves an edit of page.md, then shows the page as edited with no area's lines marked", async () => {
  const sent: unknown[] = [];
  answerEdits((edit) => {
    sent.push(edit);
    return Promise.resolve(new Response(JSON.stringify({ ...Object(page1[1]), markdown: edit.markdown, markdownMark: "edited-1", handEdited: true })));
  });
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const markdown = within(screen.getByRole("region", { name: "Markdown" }));
  expect(markdown.queryByText("Edited")).toBeNull();
  fireEvent.click(markdown.getByRole("button", { name: "Edit" }));
  const box = markdown.getByRole<HTMLTextAreaElement>("textbox", { name: "page.md" });
  expect(box.value).toContain("line 3\nline 4");
  fireEvent.change(box, { target: { value: "# by hand\n" } });
  fireEvent.click(markdown.getByRole("button", { name: "Save" }));
  expect(await markdown.findByText("Edited")).toBeDefined();
  expect(sent).toEqual([{ markdown: "# by hand\n", was: "built-1" }]);
  expect(markdown.queryByRole("textbox")).toBeNull();
  expect(markdown.getByText("# by hand").closest("li")?.getAttribute("aria-current")).toBeNull();
  expect(markdown.queryByText("Area 2: lines 3–4")).toBeNull();
  expect(markdown.getByText(/aren't marked/)).toBeDefined();
});

it("keeps what was written when page.md couldn't be saved, and while another page is shown", async () => {
  answerEdits(() => Promise.resolve(new Response("page.md changed after you began to edit it", { status: 409 })));
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  const markdown = within(screen.getByRole("region", { name: "Markdown" }));
  fireEvent.click(markdown.getByRole("button", { name: "Edit" }));
  fireEvent.change(markdown.getByRole("textbox", { name: "page.md" }), { target: { value: "mine" } });
  fireEvent.click(markdown.getByRole("button", { name: "Save" }));
  expect((await markdown.findByRole("alert")).textContent).toContain("page.md changed after you began to edit it");
  expect(markdown.getByRole<HTMLTextAreaElement>("textbox").value).toBe("mine");

  const pages = within(screen.getByRole("navigation", { name: "Pages" }));
  fireEvent.click(pages.getByRole("link", { name: /Secret/ }));
  expect(await markdown.findByText("This page has no page.md yet.")).toBeDefined();
  expect(markdown.queryByRole("textbox")).toBeNull();
  expect(markdown.queryByRole("button", { name: "Edit" })).toBeNull();
  fireEvent.click(pages.getByRole("link", { name: /Data/ }));
  expect(markdown.getByRole<HTMLTextAreaElement>("textbox").value).toBe("mine");
  fireEvent.click(markdown.getByRole("button", { name: "Cancel" }));
  expect(await markdown.findByText("line 3")).toBeDefined();
});

it("shows each page as its own save left it, when saves are answered after moving between pages", async () => {
  const answer = new Map<string, () => void>();
  const before = fetch;
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => {
    const n = /pages\/(\d)\/markdown$/.exec(url)?.[1];
    if (n === undefined || typeof init?.body !== "string") return before(url, init);
    const { markdown } = JSON.parse(init.body) as { markdown: string };
    const page = answers[`api/documents/7/pages/${n}`]?.[1];
    return new Promise((resolve) => {
      answer.set(n, () => {
        resolve(new Response(JSON.stringify({ ...Object(page), markdown, markdownMark: `edited-${n}`, handEdited: true })));
      });
    });
  });
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  const markdown = within(screen.getByRole("region", { name: "Markdown" }));
  const pages = within(screen.getByRole("navigation", { name: "Pages" }));
  const save = async (text: string) => {
    fireEvent.click(await markdown.findByRole("button", { name: "Edit" }));
    fireEvent.change(markdown.getByRole("textbox"), { target: { value: text } });
    fireEvent.click(markdown.getByRole("button", { name: "Save" }));
  };
  await save("one by hand");
  fireEvent.click(pages.getByRole("link", { name: /Page 3/ }));
  await save("three by hand");
  answer.get("3")?.();
  expect(await markdown.findByText("three by hand")).toBeDefined();
  fireEvent.click(pages.getByRole("link", { name: /Data/ }));
  await screen.findByRole("img", { name: "The page" });
  answer.get("1")?.();
  expect(await markdown.findByText("one by hand")).toBeDefined();
  expect(markdown.getByText("Edited")).toBeDefined();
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

it("shows the pictures page.md links to from the shown page's own folder", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  fireEvent.click(screen.getByRole("button", { name: "Preview" }));
  expect(screen.getByRole("img", { name: "図" }).getAttribute("src")).toBe("api/documents/7/pages/1/files/area_2.png");
  fireEvent.click(screen.getByRole("link", { name: /Page 3/ }));
  expect((await screen.findByRole("img", { name: "グラフ" })).getAttribute("src")).toBe("api/documents/7/pages/3/files/chart.png");
});

it("gives the Markdown's column the width its edge asks for", async () => {
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 0, 400, 600));
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  const edge = screen.getByRole("separator", { name: "Width of page.md" });
  const columns = edge.parentElement?.parentElement;
  expect(columns?.style.getPropertyValue("--markdown-width")).toBe("");
  fireEvent.keyDown(edge, { key: "ArrowLeft" });
  expect(columns?.style.getPropertyValue("--markdown-width")).toBe("400px");
  expect(edge.getAttribute("aria-valuenow")).toBe("400");
  vi.restoreAllMocks();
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

  const trail = screen.getByRole("navigation", { name: "Breadcrumb" });
  expect(within(trail).getAllByRole("link").map((a) => a.textContent)).toEqual(["Documents"]);
  expect(within(trail).getByRole("heading", { level: 1 }).textContent).toBe("book.xlsx");
  fireEvent.click(within(trail).getByRole("link", { name: "Documents" }));
  expect(window.location.pathname).toBe("/TOKEN/");
  expect(await screen.findByText("No documents yet.")).toBeDefined();
});

it("leads back through the document's folder when it is in one", async () => {
  answers["api/documents/7"] = [200, { ...(book[1] as object), document: { ...document, folder: "見積 2026/12" } }];
  open("/TOKEN/documents/7?page=1");
  const trail = await screen.findByRole("navigation", { name: "Breadcrumb" });
  const folder = await within(trail).findByRole("link", { name: "見積 2026/12" });
  expect(within(trail).getAllByRole("link").map((a) => a.textContent)).toEqual(["Documents", "見積 2026/12"]);
  fireEvent.click(folder);
  expect(window.location.pathname).toBe("/TOKEN/folder");
  expect(new URLSearchParams(window.location.search).get("name")).toBe("見積 2026/12");
  expect(await screen.findByText("No documents in this folder.")).toBeDefined();
});

it("says so when the app has no such document", async () => {
  open("/TOKEN/documents/8?page=1");
  expect(await screen.findByText("The app has no such document. Go back to the list.")).toBeDefined();
});

/** What the screen asked the app to change, in order. */
function changes() {
  return feedback.asked.filter((a) => a.method !== "GET").map(({ method, url, body }) => (body === undefined ? `${method} ${url}` : [method, body]));
}

it("puts the answer picked, and then a note written beside the doubt, in the draft", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  fireEvent.click(screen.getByRole("tab", { name: /^Doubts/ }));
  const card = within(screen.getByRole("article", { name: "Doubt flow-2-n2" }));
  await waitFor(() => {
    expect(card.getByRole("button", { name: "2. 線 B" }).hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(card.getByRole("button", { name: "2. 線 B" }));
  await waitFor(() => {
    expect(card.getByRole("button", { name: "2. 線 B" }).getAttribute("aria-pressed")).toBe("true");
  });
  expect(card.getByText("In the draft: Option 2")).toBeDefined();
  expect(screen.getByRole("button", { name: "Send feedback (1)" })).toBeDefined();

  fireEvent.change(card.getByRole("textbox"), { target: { value: "  どちらでもない  " } });
  fireEvent.click(card.getByRole("button", { name: "Keep the note" }));
  expect(await card.findByText("In the draft: Note: どちらでもない")).toBeDefined();
  expect(card.getByRole("button", { name: "2. 線 B" }).getAttribute("aria-pressed")).toBe("false");
  expect(screen.getByRole("button", { name: "Send feedback (1)" })).toBeDefined();

  fireEvent.click(card.getByRole("button", { name: "Take out" }));
  expect(await card.findByText("Nothing for this doubt is in the draft.")).toBeDefined();
  expect(changes()).toEqual([
    ["POST", { page: 1, id: "flow-2-n2", answer: "2" }],
    ["POST", { page: 1, id: "flow-2-n2", said: "どちらでもない" }],
    "DELETE api/documents/7/feedback/1",
  ]);
});

it("puts a note on a flow in a reply on the flow, and one on another area in the page's areas reply, as a box placed as the area is, and takes them out", async () => {
  readFlow();
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(screen.getByText("Select an area on the page to write a note on it.")).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const note = await screen.findByRole("textbox", { name: "Note on p1 · Area 2 flow" });
  fireEvent.change(note, { target: { value: "線が抜けている" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  const draft = within(await screen.findByRole("list", { name: "The draft" }));
  expect(draft.getByText("p1 · flow 2")).toBeDefined();
  expect(screen.getByRole("button", { name: "Change it in the draft" }).hasAttribute("disabled")).toBe(true);

  fireEvent.click(screen.getByRole("button", { name: /^Area 1/ }));
  fireEvent.change(await screen.findByRole("textbox", { name: "Note on p1 · Area 1 title" }), { target: { value: "見出し" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  expect(await draft.findByText("p1 · Area 1 title")).toBeDefined();
  expect(screen.getByRole("tab", { name: /^Notes/ }).textContent).toBe("Notes2");

  fireEvent.click(draft.getByRole("button", { name: "Take out p1 · flow 2" }));
  await waitFor(() => {
    expect(draft.queryByText("p1 · flow 2")).toBeNull();
  });
  fireEvent.click(draft.getByRole("button", { name: "Take out p1 · Area 1 title" }));
  expect(await screen.findByText(/Nothing is in the draft yet/)).toBeDefined();

  // The box [10, 5, 80, 10] on a page 100 x 50.
  expect(changes()).toEqual([
    ["POST", { page: 1, flow: 2, said: "線が抜けている" }],
    ["POST", { page: 1, boxes: [{ kind: "title", at: [0.1, 0.1, 0.8, 0.2], said: "見出し" }] }],
    "DELETE api/documents/7/feedback/1",
    "DELETE api/documents/7/feedback/2",
  ]);
});

it("takes a note on the selected area in the bar over the page, and goes back to words about the whole page with × or Escape", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  expect(screen.getByRole("textbox", { name: "Words about the whole page" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: /^Area 1/ }));
  expect(screen.queryByRole("textbox", { name: "Words about the whole page" })).toBeNull();
  const note = screen.getByRole("textbox", { name: "Note on area 1" });
  fireEvent.change(note, { target: { value: "見出し" } });
  fireEvent.keyDown(note, { key: "Enter" });
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  const draft = within(await screen.findByRole("list", { name: "The draft" }));
  expect(draft.getByText("p1 · Area 1 title")).toBeDefined();
  expect(draft.getByText("見出し")).toBeDefined();
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 1 title" }).value).toBe("見出し");

  fireEvent.click(screen.getByRole("button", { name: "Back to the whole page" }));
  expect(screen.getByRole("button", { name: /^Area 1/ }).getAttribute("aria-pressed")).toBe("false");
  expect(screen.queryByRole("textbox", { name: "Note on area 1" })).toBeNull();
  expect(screen.getByRole("textbox", { name: "Words about the whole page" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  fireEvent.keyDown(screen.getByRole("textbox", { name: "Note on area 2" }), { key: "Escape" });
  expect(screen.getByRole("textbox", { name: "Words about the whole page" })).toBeDefined();
  expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "title", at: [0.1, 0.1, 0.8, 0.2], said: "見出し" }] }]]);
});

it("says in the bar which note on the area its words would replace, once the draft holds another", async () => {
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  fireEvent.click(screen.getByRole("button", { name: /^Area 1/ }));
  fireEvent.change(screen.getByRole("textbox", { name: "Note on area 1" }), { target: { value: "A" } });
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.change(screen.getByRole("textbox", { name: "Note on p1 · Area 1 title" }), { target: { value: "B" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  expect((await screen.findByText(/^Replaces:/)).textContent).toBe("Replaces: B");
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on area 1" }).value).toBe("A");
});

it("puts a note on a flow build read nothing from in the page's areas reply, as the CLI takes none on it as a flow", async () => {
  const page = answers["api/documents/7/pages/1"]?.[1] as { areas: object[] };
  vi.stubGlobal("fetch", ((real: typeof fetch) => (url: string, init?: RequestInit) =>
    url === "api/documents/7/pages/1"
      ? Promise.resolve(new Response(JSON.stringify({ ...page, areas: page.areas.map((area) => ({ ...area, flow: false })) })))
      : real(url, init))(fetch));
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  fireEvent.change(await screen.findByRole("textbox", { name: "Note on p1 · Area 2 flow" }), { target: { value: "線が抜けている" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  await screen.findByText("p1 · Area 2 flow");
  expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" }] }]]);
});

const orderOf = () => screen.getByRole<HTMLInputElement>("checkbox", { name: /^Read p1 in the order of its boxes/ });

it("says a page is read in the order of its boxes, and takes it back", async () => {
  const two = [drawnAt(0, 0.8), drawnAt(0.4, 0.8)];
  await openWith(two);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  for (const on of [true, false]) {
    fireEvent.click(orderOf());
    await waitFor(() => {
      expect([orderOf().checked, orderOf().disabled]).toEqual([on, false]);
    });
  }
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: two, ordered: true }],
    ["POST", { page: 1, boxes: two }],
  ]);
});

it("offers no order of the boxes on a page with one", async () => {
  await openWith([drawnAt(0, 0.8)]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(orderOf().disabled).toBe(true);
});

it("sends the draft and shows the line to paste, with a button that copies it", async () => {
  feedback.kept.push({ id: 1, target: "p3 doubt charts", reply: { page: 3, id: "charts", answer: "accept" }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
  feedback.next = 2;
  open("/TOKEN/documents/7?page=1");
  fireEvent.click(await screen.findByRole("button", { name: "Send feedback (1)" }));
  const sent = within(await screen.findByRole("region", { name: "Sent feedback" }));
  expect(sent.getByText(/docslice answer --from で取り込む/).textContent).toBe(feedback.sends[0]?.line);
  expect(sent.getByText("/d/work/sent/replies-1.json")).toBeDefined();
  expect(sent.getByRole("button", { name: "Copy" })).toBeDefined();
  expect(screen.getByRole("button", { name: "Send feedback (0)" }).hasAttribute("disabled")).toBe(true);
  fireEvent.click(sent.getByRole("button", { name: "Close" }));
  expect(screen.queryByRole("region", { name: "Sent feedback" })).toBeNull();
});

it("says in words why a send or a save failed", async () => {
  feedback.kept.push({ id: 1, target: "p3 doubt charts", reply: { page: 3, id: "charts", answer: "accept" }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
  feedback.refuseSend = "the app has no copy of this document's file, which taking replies in needs: add the file again";
  feedback.refuseSave = "box A has no width or no height";
  open("/TOKEN/documents/7?page=1");
  fireEvent.click(await screen.findByRole("button", { name: "Send feedback (1)" }));
  expect(
    await screen.findByText("Couldn't send the feedback: the app has no copy of this document's file, which taking replies in needs: add the file again."),
  ).toBeDefined();
  expect(screen.getByRole("alert").textContent).toMatch(/^Couldn't send the feedback/);
  expect(screen.getByRole("button", { name: "Send feedback (1)" })).toBeDefined();

  fireEvent.click(screen.getByRole("tab", { name: /^Doubts/ }));
  fireEvent.click(screen.getByRole("button", { name: "1. いまのまま" }));
  expect(await screen.findByText("Couldn't save it: box A has no width or no height.")).toBeDefined();
});

it("says so when the draft can't be read, and offers nothing to change", async () => {
  vi.stubGlobal("fetch", (url: string) =>
    Promise.resolve(url.endsWith("/feedback") ? new Response("no", { status: 500 }) : new Response(JSON.stringify(answers[url]?.[1] ?? null), { status: answers[url]?.[0] ?? 404 })),
  );
  open("/TOKEN/documents/7?page=1");
  fireEvent.click(await screen.findByRole("tab", { name: /^Doubts/ }));
  expect(await screen.findByText(/The draft of feedback couldn't be read, .* Its terminal says why\./)).toBeDefined();
  expect(screen.getByRole("button", { name: "1. いまのまま" }).hasAttribute("disabled")).toBe(true);
  expect(screen.getByRole("button", { name: "Send feedback (0)" }).hasAttribute("disabled")).toBe(true);
});

/** The picture of page 1, 200 x 100 pixels at the screen's top left, which every drag and key on it goes through. */
function stage() {
  const element = screen.getByRole("group", { name: "The page, to draw boxes on" });
  element.getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: 0, width: 200, height: 100 });
  Object.assign(element, { setPointerCapture: vi.fn(), hasPointerCapture: () => true, releasePointerCapture: vi.fn() });
  return element;
}

/** Drags the pointer from one point to another, in pixels, starting on target (the picture when none is given). */
function drag(from: [number, number], to: [number, number], target: Element = stage()) {
  fireEvent.pointerDown(target, { button: 0, pointerId: 1, clientX: from[0], clientY: from[1] });
  fireEvent.pointerMove(target, { pointerId: 1, clientX: to[0], clientY: to[1] });
  fireEvent.pointerUp(target, { pointerId: 1, clientX: to[0], clientY: to[1] });
}

/** Where a drawn box's frame is, in percent of the picture. */
function placeOf(name: string) {
  const frame = screen.getByRole("button", { name }).parentElement;
  return [frame?.style.left, frame?.style.top, frame?.style.width, frame?.style.height];
}

/** The part of drawn box index that a drag takes hold of: its handle on a side or corner, or its link knob. */
function grip(index: number, which: string) {
  const element = window.document.querySelector(`[data-box="${String(index)}"] [data-grip="${which}"]`);
  if (element === null) throw new Error(`box ${String(index)} has no ${which}`);
  return element;
}

/** Opens page 1 with the draft holding boxes, loads its picture, and waits until the draft can be changed. */
async function openWith(boxes: object[] = []) {
  if (boxes.length > 0) {
    feedback.kept.push({ id: 1, target: "p1 areas", reply: { page: 1, boxes }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
    feedback.next = 2;
  }
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  await screen.findByText(/^Drag over the page to draw a box|^This page holds/);
  stage();
}

/** Waits until the change on its way is in the draft. */
async function settled() {
  await waitFor(() => {
    expect(screen.getByRole("status").textContent).not.toBe("");
    expect(feedback.asked.length).toBeGreaterThan(0);
  });
  await waitFor(() => {
    expect(within(screen.getByRole("group", { name: /^Box / })).getByRole("button", { name: "Take it out" }).hasAttribute("disabled")).toBe(false);
  });
}

const area2Note = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
const drawnAt = (left: number, top: number, extra: object = {}) => ({ kind: "note", at: [left, top, 0.2, 0.2], said: "", ...extra });

it("puts a box dragged out over the page in the draft at once, its kind left open, and changes its kind, note and link in the bar", async () => {
  await openWith([area2Note]);
  drag([180, 90], [20, 80]);

  const box = await screen.findByRole("button", { name: "Box B, ?" });
  expect(box.getAttribute("aria-pressed")).toBe("true");
  expect(placeOf("Box B, ?")).toEqual(["10%", "80%", "80%", "10%"]);
  const bar = within(screen.getByRole("group", { name: "Box B" }));
  const kinds = bar.getByRole<HTMLSelectElement>("combobox", { name: "Kind of box B" });
  expect(kinds.value).toBe("?");
  expect([...kinds.options].map((o) => o.value).slice(-2)).toEqual(["omit", "?"]);

  fireEvent.change(kinds, { target: { value: "omit" } });
  await settled();
  const note = bar.getByRole("textbox", { name: "Note on box B" });
  fireEvent.change(note, { target: { value: " ページ番号 " } });
  fireEvent.keyDown(note, { key: "Enter" });
  await settled();
  fireEvent.blur(note);
  const links = bar.getByRole<HTMLSelectElement>("combobox", { name: "What box B is linked to" });
  expect([...links.options].map((o) => o.text)).toEqual(["Not linked", "Linked to Box A, the note on Area 2", "Linked to Area 1 title", "Linked to Area 2 flow"]);
  fireEvent.change(links, { target: { value: "box A" } });
  await settled();
  fireEvent.change(bar.getByRole("combobox", { name: "What box B is to what it is linked to" }), { target: { value: "refer" } });
  await settled();

  expect(screen.getByRole("button", { name: "Link from Box B to Box A: referred to from it" })).toBeDefined();
  expect(screen.getByRole("button", { name: "Box B, omit: ページ番号" })).toBeDefined();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(within(screen.getByRole("list", { name: "The draft" })).getByText("p1 · Box B omit, referred to from Box A")).toBeDefined();

  const drawn = { kind: "?", at: [0.1, 0.8, 0.8, 0.1], said: "" };
  const omitted = { ...drawn, kind: "omit" };
  const noted = { ...omitted, said: "ページ番号" };
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [area2Note, drawn] }],
    ["POST", { page: 1, boxes: [area2Note, omitted] }],
    ["POST", { page: 1, boxes: [area2Note, noted] }],
    ["POST", { page: 1, boxes: [area2Note, { ...noted, as: "on", to: "A" }] }],
    ["POST", { page: 1, boxes: [area2Note, { ...noted, as: "refer", to: "A" }] }],
  ]);
});

it("selects the area under a click that doesn't drag, and draws nothing", async () => {
  await openWith();
  const area = screen.getByRole("button", { name: /^Area 2, flow/ });
  fireEvent.pointerDown(area, { button: 0, pointerId: 1, clientX: 40, clientY: 45 });
  fireEvent.pointerMove(area, { pointerId: 1, clientX: 42, clientY: 46 });
  fireEvent.pointerUp(area, { pointerId: 1, clientX: 42, clientY: 46 });
  fireEvent.click(area);
  expect(area.getAttribute("aria-pressed")).toBe("true");

  drag([10, 10], [17, 60]);
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  expect(changes()).toEqual([]);
});

/** How wide the picture of the page is drawn, in percent of its pane, as the picture and the bar say. */
function zoomed() {
  const said = within(screen.getByRole("group", { name: "Zoom" })).getByText(/%$/).textContent;
  expect(`${String(Math.round(parseFloat(stage().style.width)))}%`).toBe(said);
  return said;
}

/** The element that scrolls the page's picture. */
function pane() {
  const element = screen.getByRole("group", { name: "The page, to draw boxes on" }).parentElement;
  if (element === null) throw new Error("the picture has no pane");
  return element;
}

/** Turns the wheel over the page's pane by deltaY, in pixels, with ctrl held when ctrl is true. */
function wheel(deltaY: number, ctrl: boolean) {
  fireEvent.wheel(pane(), { deltaY, ctrlKey: ctrl, clientX: 50, clientY: 50 });
}

it("zooms the page from its pane's width to eight times it, by the bar, the keys and ctrl with the wheel, and starts the page again at its pane's width", async () => {
  await openWith();
  const bar = within(screen.getByRole("group", { name: "Zoom" }));
  expect(zoomed()).toBe("100%");
  expect(bar.getByRole("button", { name: "Zoom out" }).hasAttribute("disabled")).toBe(true);
  expect(bar.getByRole("button", { name: "Fit" }).hasAttribute("disabled")).toBe(true);

  fireEvent.click(bar.getByRole("button", { name: "Zoom in" }));
  expect(zoomed()).toBe("125%");
  fireEvent.keyDown(stage(), { key: "+" });
  expect(zoomed()).toBe("156%");
  fireEvent.keyDown(stage(), { key: "-" });
  expect(zoomed()).toBe("125%");
  fireEvent.keyDown(stage(), { key: "+", metaKey: true });
  expect(zoomed()).toBe("125%");
  fireEvent.click(bar.getByRole("button", { name: "Zoom out" }));
  expect(zoomed()).toBe("100%");

  wheel(-200 * Math.log(2), true);
  expect(zoomed()).toBe("200%");
  wheel(-200, false);
  expect(zoomed()).toBe("200%");
  fireEvent.keyDown(stage(), { key: "0" });
  expect(zoomed()).toBe("100%");
  // A wheel that counts in lines, as Firefox's does with a mouse, of 16 pixels each.
  fireEvent.wheel(pane(), { deltaY: (-200 * Math.log(2)) / 16, deltaMode: 1, ctrlKey: true, clientX: 50, clientY: 50 });
  expect(zoomed()).toBe("200%");
  fireEvent.keyDown(stage(), { key: "0" });
  // Safari's pinch, its fingers twice as far apart and then three times as far as when they were put down.
  fireEvent(pane(), new Event("gesturestart", { cancelable: true }));
  for (const scale of [2, 3]) fireEvent(pane(), Object.assign(new Event("gesturechange", { cancelable: true }), { scale, clientX: 50, clientY: 50 }));
  expect(zoomed()).toBe("300%");
  fireEvent.keyDown(stage(), { key: "0" });

  for (let i = 0; i < 12; i += 1) fireEvent.click(bar.getByRole("button", { name: "Zoom in" }));
  expect(zoomed()).toBe("800%");
  expect(bar.getByRole("button", { name: "Zoom in" }).hasAttribute("disabled")).toBe(true);
  fireEvent.click(bar.getByRole("button", { name: "Fit" }));
  expect(zoomed()).toBe("100%");

  fireEvent.click(bar.getByRole("button", { name: "Zoom in" }));
  fireEvent.click(screen.getByRole("link", { name: /Page 3/ }));
  await screen.findByText(/This sheet is a chart and nothing else/);
  fireEvent.click(screen.getByRole("link", { name: /Data/ }));
  await screen.findByRole("img", { name: "The page" });
  expect(zoomed()).toBe("100%");
});

it("keeps where a box began on the picture when the picture is zoomed while it is drawn", async () => {
  await openWith();
  const picture = stage();
  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 20, clientY: 10 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 40, clientY: 30 });
  wheel(-200 * Math.log(2), true);
  // Twice as wide, as the zoom draws it.
  picture.getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: 0, width: 400, height: 200 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 200, clientY: 100 });
  fireEvent.pointerUp(picture, { pointerId: 1, clientX: 200, clientY: 100 });

  await screen.findByRole("button", { name: "Box A, ?" });
  expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "?", at: [0.1, 0.1, 0.4, 0.4], said: "" }] }]]);
});

it("scrolls the pane while a box is drawn at its edge, the box following, but not for a press near the edge", async () => {
  await openWith();
  const picture = stage();
  const view = pane();
  // A pane 100 pixels square at the screen's top left, over a picture twice as wide that it scrolls up to 100 pixels.
  let left = 0;
  Object.defineProperty(view, "clientWidth", { value: 100 });
  Object.defineProperty(view, "clientHeight", { value: 100 });
  Object.defineProperty(view, "scrollTop", { get: () => 0, set: () => undefined });
  Object.defineProperty(view, "scrollLeft", {
    get: () => left,
    set: (to: number) => {
      left = Math.min(Math.max(to, 0), 100);
    },
  });
  view.getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: 0, width: 100, height: 100 });
  picture.getBoundingClientRect = () => DOMRect.fromRect({ x: -left, y: 0, width: 200, height: 100 });

  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 90, clientY: 50 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 99, clientY: 55 });
  await new Promise((done) => setTimeout(done, 100));
  expect(left).toBe(0);
  fireEvent.keyDown(picture, { key: "Escape" });

  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 20, clientY: 20 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 50, clientY: 50 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 99, clientY: 59 });
  await waitFor(() => {
    expect(left).toBe(100);
  });
  // The box being drawn reaches the point of the picture now under the pointer.
  await waitFor(() => {
    expect(screen.getByRole("group", { name: "Boxes drawn" }).lastElementChild?.getAttribute("style")).toMatch(/width: 89\.5%/);
  });
  fireEvent.pointerUp(picture, { pointerId: 1, clientX: 99, clientY: 59 });

  await screen.findByRole("button", { name: "Box A, ?" });
  expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "?", at: [0.1, 0.2, 0.895, 0.39], said: "" }] }]]);
});

it("zooms the page with two fingers spread on it, ending the box the first began", async () => {
  await openWith();
  const touch = { button: 0, pointerType: "touch" };
  fireEvent.pointerDown(stage(), { ...touch, pointerId: 1, clientX: 50, clientY: 50 });
  fireEvent.pointerMove(stage(), { ...touch, pointerId: 1, clientX: 60, clientY: 50 });
  fireEvent.pointerDown(stage(), { ...touch, pointerId: 2, clientX: 105, clientY: 50 });
  fireEvent.pointerMove(stage(), { ...touch, pointerId: 2, clientX: 150, clientY: 50 });
  expect(zoomed()).toBe("200%");
  fireEvent.pointerUp(stage(), { ...touch, pointerId: 2, clientX: 150, clientY: 50 });
  fireEvent.pointerMove(stage(), { ...touch, pointerId: 1, clientX: 190, clientY: 90 });
  fireEvent.pointerUp(stage(), { ...touch, pointerId: 1, clientX: 190, clientY: 90 });

  expect(zoomed()).toBe("200%");
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  expect(changes()).toEqual([]);
});

it("moves a box dragged by its body and resizes it by a handle, keeping it where it was put while the draft takes it", async () => {
  await openWith([area2Note, drawnAt(0.5, 0.5)]);
  const tag = screen.getByRole("button", { name: "Box B, note" });
  // The picture moves 50 pixels down under a pointer that is pressed and let go without moving: a click, no move.
  fireEvent.pointerDown(tag, { button: 0, pointerId: 1, clientX: 110, clientY: 55 });
  stage().getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: 50, width: 200, height: 100 });
  fireEvent.pointerUp(tag, { pointerId: 1, clientX: 110, clientY: 55 });
  fireEvent.click(tag);
  expect(tag.getAttribute("aria-pressed")).toBe("true");
  expect(changes()).toEqual([]);
  stage();
  fireEvent.pointerDown(tag, { button: 0, pointerId: 1, clientX: 110, clientY: 55 });
  fireEvent.pointerMove(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  expect(placeOf("Box B, note")).toEqual(["60%", "60%", "20%", "20%"]);
  fireEvent.pointerUp(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  fireEvent.click(tag);
  expect(tag.getAttribute("aria-pressed")).toBe("true");
  expect(placeOf("Box B, note")).toEqual(["60%", "60%", "20%", "20%"]);
  await settled();

  drag([160, 80], [170, 90], grip(1, "se"));
  await settled();
  drag([120, 60], [500, 60], grip(1, "w"));
  await settled();
  expect(placeOf("Box B, note")).toEqual(["81%", "60%", "4%", "30%"]);

  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [area2Note, { ...drawnAt(0.6, 0.6) }] }],
    ["POST", { page: 1, boxes: [area2Note, { ...drawnAt(0.6, 0.6), at: [0.6, 0.6, 0.25, 0.3] }] }],
    ["POST", { page: 1, boxes: [area2Note, { ...drawnAt(0.6, 0.6), at: [0.81, 0.6, 0.04, 0.3] }] }],
  ]);
});

it("puts a moved box back where the draft has it when the app refuses the move", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  feedback.refuseSave = "the app is down";
  drag([110, 55], [130, 65], screen.getByRole("button", { name: "Box A, note" }));
  expect(await screen.findByText("Couldn't save it: the app is down.")).toBeDefined();
  expect(placeOf("Box A, note")).toEqual(["50%", "50%", "20%", "20%"]);
});

it("moves the selected box with the arrow keys, saving when the key is let go, takes it out with Delete and lets it go with Escape", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.1, 0.1)]);
  const picture = stage();
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  expect(placeOf("Box A, note")).toEqual(["51%", "50%", "20%", "20%"]);
  expect(changes()).toEqual([]);
  fireEvent.keyUp(picture, { key: "ArrowRight" });
  await settled();
  fireEvent.keyDown(picture, { key: "ArrowDown", shiftKey: true });
  fireEvent.keyUp(picture, { key: "ArrowDown" });
  await settled();
  fireEvent.keyDown(picture, { key: "ArrowLeft", altKey: true });
  fireEvent.keyUp(picture, { key: "ArrowLeft" });
  await settled();

  fireEvent.keyDown(picture, { key: "Escape" });
  expect(screen.queryByRole("group", { name: "Box A" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  fireEvent.keyDown(picture, { key: "Delete" });
  await waitFor(() => {
    expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["A note"]);
  });
  expect(screen.queryByRole("group", { name: /^Box / })).toBeNull();

  const moved = { ...drawnAt(0.51, 0.55), at: [0.51, 0.55, 0.195, 0.2] };
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0.51, 0.5), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.51, 0.55), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [moved, drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [moved] }],
  ]);
});

it("links a box to the area its knob is dropped on, shows the link as an arrow, and takes it off with Delete", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.75, 0.75)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const knob = grip(0, "link");
  fireEvent.pointerDown(knob, { button: 0, pointerId: 1, clientX: 150, clientY: 60 });
  fireEvent.pointerMove(knob, { pointerId: 1, clientX: 190, clientY: 5 });
  fireEvent.pointerUp(knob, { pointerId: 1, clientX: 190, clientY: 5 });
  expect(changes()).toEqual([]);

  drag([150, 60], [60, 60], grip(0, "link"));
  await settled();
  const arrow = screen.getByRole("button", { name: "Link from Box A to Area 2: a note on it" });
  expect(arrow.getAttribute("aria-pressed")).toBe("true");
  drag([150, 60], [165, 85], grip(0, "link"));
  await settled();
  fireEvent.keyDown(screen.getByRole("button", { name: "Link from Box A to Box B: a note on it" }), { key: "Delete" });
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: /^Link from/ })).toBeNull();
  });
  expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["A note", "B note"]);

  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { as: "on", to: 2, toArea: area2 }), drawnAt(0.75, 0.75)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { as: "on", to: "B" }), drawnAt(0.75, 0.75)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5), drawnAt(0.75, 0.75)] }],
  ]);
});

it("names a box linked to by its new letter when a box before it is taken out, and takes a selected box out", async () => {
  await openWith([area2Note, drawnAt(0, 0.8), drawnAt(0.5, 0.8, { as: "refer", to: "B" }), drawnAt(0.7, 0.8, { as: "on", to: "A" })]);
  expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["B note", "C note", "D note"]);

  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: "Box D, note" })).toBeNull();
  });
  expect(screen.getByRole("button", { name: "Link from Box B to Box A: referred to from it" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  fireEvent.click(within(screen.getByRole("group", { name: "Box B" })).getByRole("button", { name: "Take it out" }));
  await waitFor(() => {
    expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["A note", "B note"]);
  });
  expect(screen.queryByRole("group", { name: /^Box / })).toBeNull();

  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0, 0.8), drawnAt(0.5, 0.8, { as: "refer", to: "A" }), drawnAt(0.7, 0.8)] }],
    ["POST", { page: 1, boxes: [drawnAt(0, 0.8), drawnAt(0.7, 0.8)] }],
  ]);
});

it("stops a drag on Escape, takes no box too small to be meant, and draws only with the main button and the pointer that started", async () => {
  await openWith();
  const picture = stage();
  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 100, clientY: 60 });
  fireEvent.keyDown(picture, { key: "Escape" });
  fireEvent.pointerUp(picture, { pointerId: 1, clientX: 100, clientY: 60 });
  drag([10, 10], [17, 60]);
  fireEvent.pointerDown(picture, { button: 2, pointerId: 1, clientX: 10, clientY: 10 });
  fireEvent.pointerUp(picture, { button: 2, pointerId: 1, clientX: 100, clientY: 60 });
  expect(changes()).toEqual([]);

  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 20, clientY: 10 });
  fireEvent.pointerDown(picture, { button: 0, pointerId: 2, clientX: 150, clientY: 90 });
  fireEvent.pointerMove(picture, { pointerId: 2, clientX: 190, clientY: 95 });
  fireEvent.pointerCancel(picture, { pointerId: 2 });
  fireEvent.pointerUp(picture, { pointerId: 2, clientX: 190, clientY: 95 });
  // The picture scrolls 40 pixels up under the pointer before it lets go.
  picture.getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: -40, width: 200, height: 100 });
  fireEvent.pointerUp(picture, { pointerId: 1, clientX: 120, clientY: 20 });
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "?", at: [0.1, 0.1, 0.5, 0.5], said: "" }] }]]);
  });
});

it("says why a box drawn wasn't taken, and draws the next one", async () => {
  await openWith();
  feedback.refuseSave = "the app is down";
  drag([20, 10], [120, 60]);
  expect(await screen.findByText("Couldn't save it: the app is down.")).toBeDefined();
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  feedback.refuseSave = null;
  drag([20, 10], [120, 60]);
  expect(await screen.findByRole("button", { name: "Box A, ?" })).toBeDefined();
  expect(screen.queryByText("Couldn't save it: the app is down.")).toBeNull();
});

it("draws no more boxes on a page that holds as many as the draft takes", async () => {
  const boxes = Array.from({ length: 52 }, (_, i) => ({ kind: "note", at: [(i % 10) / 10, Math.floor(i / 10) / 10, 0.05, 0.05], said: "" }));
  await openWith(boxes);
  expect(screen.getByRole("button", { name: "Box AZ, note" })).toBeDefined();
  expect(screen.getByRole("status").textContent).toBe("This page holds 52 boxes, the most the draft takes for a page.");
  drag([195, 95], [199, 99]);
  drag([2, 98], [60, 99]);
  expect(changes()).toEqual([]);
});

it("links nothing when a box's dot is dropped back on the box, even over an area", async () => {
  await openWith([drawnAt(0.1, 0.4)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  drag([70, 50], [40, 50], grip(0, "link"));
  await new Promise((resolve) => setTimeout(resolve, 20));
  expect(changes()).toEqual([]);
});

it("keeps a note's box on its area when its kind was changed, drawing no box for it, and changes its note leaving the kind", async () => {
  const changed = { ...area2Note, kind: "title" };
  await openWith([changed]);
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(within(screen.getByRole("list", { name: "The draft" })).getByText("p1 · Area 2 as title")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  expect(note.value).toBe("線が抜けている");
  fireEvent.change(note, { target: { value: "見出しにする" } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, boxes: [{ ...changed, said: "見出しにする" }] }]]);
  });
});

it("starts each area's note from its own box among the page's", async () => {
  await openWith([{ kind: "title", at: [0.1, 0.1, 0.8, 0.2], said: "見出しの話" }, area2Note, drawnAt(0, 0.8, { said: "引いた枠の話" })]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  for (const [name, said] of [["Area 1 title", "見出しの話"], ["Area 2 flow", "線が抜けている"]] as const) {
    fireEvent.click(screen.getByRole("button", { name: new RegExp(`^${name.slice(0, 6)},`) }));
    expect((await screen.findByRole<HTMLTextAreaElement>("textbox", { name: `Note on p1 · ${name}` })).value).toBe(said);
  }
});

it("reads and keeps an area's note in its own page's reply, not another page's", async () => {
  const [status, page1] = answers["api/documents/7/pages/1"] ?? [404, null];
  answers["api/documents/7/pages/5"] = [status, { ...Object(page1), n: 5 }];
  const keep = (id: number, page: number, said: string) => ({ id, target: `p${String(page)} areas`, reply: { page, boxes: [{ ...area2Note, said }] }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
  feedback.kept.push(keep(1, 1, "1 ページ目"), keep(2, 5, "5 ページ目"));
  open("/TOKEN/documents/7?page=5");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p5 · Area 2 flow" });
  expect(note.value).toBe("5 ページ目");
  fireEvent.change(note, { target: { value: "直した" } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 5, boxes: [{ ...area2Note, said: "直した" }] }]]);
  });
});

/** Takes drawn box index, one of two, out in the panel while a drag of it is under way, then drops it; what was asked of the draft. */
async function dropAfterTakingOut(index: number, label: string) {
  const target = grip(index, "move");
  fireEvent.pointerDown(target, { button: 0, pointerId: 1, clientX: 30, clientY: 50 });
  fireEvent.pointerMove(target, { pointerId: 1, clientX: 60, clientY: 50 });
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: `Take out ${label}` }));
  await waitFor(() => {
    expect(changes()).toHaveLength(1);
    expect(screen.getAllByRole("button", { name: /^Take out p1/ })).toHaveLength(1);
  });
  fireEvent.pointerUp(stage(), { pointerId: 1, clientX: 60, clientY: 50 });
  await new Promise((resolve) => setTimeout(resolve, 20));
  return changes();
}

it("moves no other box when the one being dragged is taken out before it is dropped", async () => {
  const left = drawnAt(0.7, 0.8);
  await openWith([drawnAt(0, 0.4), left]);
  expect(await dropAfterTakingOut(0, "p1 · Box A note")).toEqual([["POST", { page: 1, boxes: [left] }]]);
});

it("moves no area's note that takes the dragged box's place, where areas share it", async () => {
  const [status, page1] = answers["api/documents/7/pages/1"] ?? [404, null];
  const box = [10, 20, 40, 25];
  const areas = ["flow", "table"].map((kind, i) => ({ n: i + 1, kind, label: "", box, pageMdLines: null, flow: false, omitted: false }));
  answers["api/documents/7/pages/1"] = [status, { ...Object(page1), areas }];
  try {
    await openWith([{ ...area2Note, kind: "title" }, area2Note]);
    expect(await dropAfterTakingOut(0, "p1 · Box A title")).toEqual([["POST", { page: 1, boxes: [area2Note] }]]);
  } finally {
    answers["api/documents/7/pages/1"] = [status, page1];
  }
});

it("names a box whose kind was changed by its area in the link's arrow, the bar and the draft alike", async () => {
  await openWith([{ ...area2Note, kind: "title" }, drawnAt(0.7, 0.8, { as: "on", to: "A" })]);
  expect(screen.getByRole("button", { name: "Link from Box B to Area 2 as title: a note on it" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  const linked = screen.getByRole<HTMLSelectElement>("combobox", { name: "What box B is linked to" });
  expect(linked.selectedOptions[0]?.textContent).toBe("Linked to Area 2 as title");
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(screen.getByText("p1 · Box B note, a note on Area 2 as title")).toBeDefined();
});

it("says beside a box in the draft that no area is there now, and sends it as any other", async () => {
  const onNone = { kind: "?", at: [0.6, 0.3, 0.3, 0.15], said: "" }; // over area 2 were the page as tall as it is wide
  feedback.kept.push({ id: 9, target: "p3 areas", reply: { page: 3, boxes: [onNone] }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
  await openWith([area2Note, onNone]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  const said = within(screen.getByRole("list", { name: "The draft" }))
    .getAllByRole("listitem")
    .map((item) => item.textContent);
  expect(said).toEqual(["p3 · Box A ?DraftTake out", "p1 · Area 2 flow線が抜けているDraftTake out", "p1 · Box B ?No area here nowDraftTake out"]);
  fireEvent.click(screen.getByRole("button", { name: "Send feedback (3)" }));
  await waitFor(() => {
    expect(feedback.kept.every((k) => k.sent !== null)).toBe(true);
  });
  expect(feedback.kept.map((k) => k.reply)).toEqual([
    { page: 3, boxes: [onNone] },
    { page: 1, boxes: [area2Note, onNone] },
  ]);
});

it("shows the words of the other box on an area once the area's note is taken out, so they aren't replaced unseen", async () => {
  await openWith([area2Note, { ...area2Note, kind: "title", said: "見出しの話" }]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  expect(note().value).toBe("線が抜けている");
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(note().value).toBe("見出しの話");
  });
  expect(screen.getByRole("button", { name: "Change it in the draft" }).hasAttribute("disabled")).toBe(true);
});

it("keeps words being written on an area when its note is taken out and another box is on it, and shows the words they would replace", async () => {
  const other = { ...area2Note, kind: "title", said: "見出しの話" };
  await openWith([area2Note, other]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  fireEvent.change(note, { target: { value: "書きかけ" } });
  expect(screen.queryByText(/^The draft now holds another note/)).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  expect((await screen.findByText(/^The draft now holds another note/)).textContent).toContain("見出しの話");
  expect(note.value).toBe("書きかけ");
  await waitFor(() => {
    expect(note.disabled).toBe(false);
  });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await waitFor(() => {
    expect(screen.queryByText(/^The draft now holds another note/)).toBeNull();
  });
  expect(changes().at(-1)).toEqual(["POST", { page: 1, boxes: [{ ...other, said: "書きかけ" }] }]);
  expect(note.value).toBe("書きかけ");
});

it.each([
  ["no box is left on it", []],
  ["the box left on it says nothing", [{ kind: "title", at: [0.1, 0.4, 0.4, 0.5], said: "" }]],
])("warns of no words replaced when an area's note is taken out and %s", async (_, rest) => {
  await openWith([area2Note, ...rest]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  fireEvent.change(note, { target: { value: "書きかけ" } });
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(changes()).toHaveLength(1);
    expect(note.disabled).toBe(false);
  });
  expect(note.value).toBe("書きかけ");
  expect(screen.queryByText(/^The draft now holds another note/)).toBeNull();
});

it("keeps words being written on an area when a box without words is drawn over it or moved onto it", async () => {
  // The area is at [0.1, 0.4, 0.4, 0.5]; one step of an arrow key is 0.005.
  await openWith([{ kind: "note", at: [0.095, 0.4, 0.4, 0.5], said: "" }]);
  const write = async (words: string) => {
    fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
    fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
    const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
    fireEvent.change(note, { target: { value: words } });
    return note;
  };
  const keeps = async (note: HTMLTextAreaElement, words: string, asked: number) => {
    await waitFor(() => {
      expect(changes()).toHaveLength(asked);
      expect(note.disabled).toBe(false);
    });
    expect(screen.getAllByText(/^p1 · Area 2 as/)).toHaveLength(asked);
    expect(note.value).toBe(words);
    expect(screen.queryByText(/^The draft now holds another note/)).toBeNull();
  };
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const note = await write("書きかけ");
  fireEvent.keyDown(stage(), { key: "ArrowRight" });
  fireEvent.keyUp(stage(), { key: "ArrowRight" });
  await keeps(note, "書きかけ", 1);
  drag([20, 40], [100, 90]);
  await keeps(note, "書きかけ", 2);
});

it("keeps an area's words typed back to the note taken out when the next box on it is taken out too", async () => {
  await openWith([area2Note, { ...area2Note, kind: "title", said: "二つめ" }, { ...area2Note, kind: "omit", said: "三つめ" }]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  const warns = async (words: string) => {
    await waitFor(() => {
      expect(screen.getByText(/^The draft now holds another note/).textContent).toContain(words);
      expect(note.disabled).toBe(false);
    });
  };
  fireEvent.change(note, { target: { value: "線が抜けている。直す" } });
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await warns("二つめ");
  fireEvent.change(note, { target: { value: "線が抜けている" } });
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 as title" }));
  await warns("三つめ");
  expect(note.value).toBe("線が抜けている");
});

it("shows the words of the other box on an area once the note just kept on it is taken out", async () => {
  await openWith([area2Note, { ...area2Note, kind: "title", said: "二つめ" }]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  fireEvent.change(note, { target: { value: "書いた" } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await waitFor(() => {
    expect(changes()).toHaveLength(1);
    expect(note.disabled).toBe(false);
  });
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(note.value).toBe("二つめ");
  });
});

it("keeps the words written on an area when the app refuses them", async () => {
  await openWith([area2Note]);
  feedback.refuseSave = "the app is down";
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  fireEvent.change(note, { target: { value: "書きかけ" } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  expect(await screen.findByText("Couldn't save it: the app is down.")).toBeDefined();
  await waitFor(() => {
    expect(note.disabled).toBe(false);
  });
  expect(note.value).toBe("書きかけ");
});

it("starts an area's empty note from the words of a box moved onto it", async () => {
  await openWith([{ kind: "note", at: [0.095, 0.4, 0.4, 0.5], said: "動かした枠の話" }]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note: 動かした枠の話" }));
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  expect(note.value).toBe("");
  fireEvent.keyDown(stage(), { key: "ArrowRight" });
  fireEvent.keyUp(stage(), { key: "ArrowRight" });
  await waitFor(() => {
    expect(note.value).toBe("動かした枠の話");
  });
});

it("leaves what is written on an area when its only note is taken out", async () => {
  await openWith([area2Note]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await screen.findByRole("button", { name: "Add to the draft" });
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" }).value).toBe("線が抜けている");
});

it("drops the selection when the place it was at holds another box, after the panel takes one out and adds one", async () => {
  await openWith([area2Note, drawnAt(0, 0.8), drawnAt(0.4, 0.8), drawnAt(0.7, 0.8)]);
  fireEvent.click(screen.getByRole("button", { name: "Box C, note" }));
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: "Box D, note" })).toBeNull();
  });
  await waitFor(() => {
    expect(screen.getByRole("button", { name: "Box A, note" }).hasAttribute("disabled")).toBe(false);
  });
  // A box added from elsewhere puts the count back where it was when C was selected.
  fireEvent.click(screen.getByRole("button", { name: /^Area 1,/ }));
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  const note = await screen.findByRole("textbox", { name: "Note on p1 · Area 1 title" });
  fireEvent.change(note, { target: { value: "見出し" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  await waitFor(() => {
    expect(changes()).toHaveLength(2);
  });
  await waitFor(() => {
    expect(screen.getAllByRole("button", { name: /^Box / }).filter((b) => b.getAttribute("aria-pressed") === "true")).toEqual([]);
  });
});

it("selects no area with the click that ends a draw stopped by Escape", async () => {
  await openWith();
  const area = screen.getByRole("button", { name: /^Area 2, flow/ });
  fireEvent.pointerDown(area, { button: 0, pointerId: 1, clientX: 30, clientY: 45 });
  fireEvent.pointerMove(area, { pointerId: 1, clientX: 70, clientY: 80 });
  fireEvent.keyDown(stage(), { key: "Escape" });
  fireEvent.pointerUp(area, { pointerId: 1, clientX: 70, clientY: 80 });
  fireEvent.click(area);
  expect(area.getAttribute("aria-pressed")).toBe("false");
  expect(changes()).toEqual([]);
});

it("takes out only the selected box with Delete, not with another box's or an area's tag focused", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.1, 0.1)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.keyDown(screen.getByRole("button", { name: "Box B, note" }), { key: "Delete" });
  fireEvent.keyDown(screen.getByRole("button", { name: /^Area 1,/ }), { key: "Backspace" });
  expect(changes()).toEqual([]);
  fireEvent.keyDown(screen.getByRole("button", { name: "Box A, note" }), { key: "Delete" });
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, boxes: [drawnAt(0.1, 0.1)] }]]);
  });
});

it("changes nothing on the page while another change is on its way", async () => {
  await openWith([drawnAt(0.5, 0.5, { as: "on", to: 2 }), drawnAt(0.1, 0.1)]);
  drag([110, 55], [130, 65], screen.getByRole("button", { name: "Box A, note" }));
  expect(window.document.querySelector("[data-grip='se'], [data-grip='link']")).toBeNull();
  expect(within(screen.getByRole("group", { name: "Box A" })).getByRole("button", { name: "Take it out" }).hasAttribute("disabled")).toBe(true);
  fireEvent.keyDown(screen.getByRole("button", { name: "Link from Box A to Area 2: a note on it" }), { key: "Delete" });
  fireEvent.keyDown(stage(), { key: "Delete" });
  const other = screen.getByRole("button", { name: "Box B, note" });
  fireEvent.pointerDown(other, { button: 0, pointerId: 1, clientX: 30, clientY: 15 });
  fireEvent.pointerMove(other, { pointerId: 1, clientX: 60, clientY: 30 });
  expect(placeOf("Box B, note")).toEqual(["10%", "10%", "20%", "20%"]);
  fireEvent.pointerUp(other, { pointerId: 1, clientX: 60, clientY: 30 });
  await settled();
  expect(window.document.querySelectorAll("[data-grip='link']")).toHaveLength(1);
  expect(changes()).toEqual([["POST", { page: 1, boxes: [drawnAt(0.6, 0.6, { as: "on", to: 2 }), drawnAt(0.1, 0.1)] }]]);
});

it("saves a box moved by the keys when the focus leaves the picture before the key is let go, and ignores Cmd or Ctrl with an arrow", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  const picture = stage();
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.keyDown(picture, { key: "ArrowRight", metaKey: true });
  fireEvent.keyDown(picture, { key: "ArrowRight", ctrlKey: true });
  expect(placeOf("Box A, note")).toEqual(["50%", "50%", "20%", "20%"]);
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  fireEvent.blur(picture);
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, boxes: [drawnAt(0.505, 0.5)] }]]);
  });
});

it("selects no area with the click that ends a box drawn over it", async () => {
  await openWith();
  const area = screen.getByRole("button", { name: /^Area 2, flow/ });
  drag([30, 45], [70, 80], area);
  fireEvent.click(area);
  expect(area.getAttribute("aria-pressed")).toBe("false");
  expect(await screen.findByRole("button", { name: "Box A, ?" })).toBeDefined();
});

it("moves a box up with ArrowUp and takes it out with Backspace, takes no key during a drag, and leaves Escape to the page when nothing is selected", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.1, 0.1)]);
  const picture = stage();
  const escapes = vi.fn();
  const listen = (event: KeyboardEvent) => {
    if (event.key === "Escape") escapes();
  };
  window.document.addEventListener("keydown", listen);
  fireEvent.keyDown(picture, { key: "Escape" });
  expect(escapes).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.keyDown(picture, { key: "Escape" });
  window.document.removeEventListener("keydown", listen);
  expect(escapes).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("group", { name: "Box A" })).toBeNull();

  const tag = screen.getByRole("button", { name: "Box A, note" });
  fireEvent.pointerDown(tag, { button: 0, pointerId: 1, clientX: 110, clientY: 55 });
  fireEvent.pointerMove(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  fireEvent.keyUp(picture, { key: "ArrowRight" });
  fireEvent.pointerUp(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  await settled();
  fireEvent.keyDown(picture, { key: "ArrowUp" });
  fireEvent.keyUp(picture, { key: "ArrowUp" });
  await settled();
  fireEvent.keyDown(picture, { key: "Backspace" });
  await waitFor(() => {
    expect(changes()).toHaveLength(3);
  });

  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0.6, 0.6), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.6, 0.595), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.1, 0.1)] }],
  ]);
});

it("keeps how a slide's box is to be laid out apart from its note, through a move and a link, shows it in the draft, and lets it go when emptied", async () => {
  readSlides();
  await openWith([drawnAt(0.1, 0.1, { said: "表です", reshape: "行が月" }), drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note: 表です" }));
  const bar = within(screen.getByRole("group", { name: "Box A" }));
  const layout = bar.getByRole<HTMLTextAreaElement>("textbox", { name: "Layout of box A" });
  expect(layout.value).toBe("行が月");
  expect(bar.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on box A" }).value).toBe("表です");

  fireEvent.change(layout, { target: { value: " 行が月、 列が店 " } });
  fireEvent.keyDown(layout, { key: "Enter", shiftKey: true });
  fireEvent.keyDown(layout, { key: "Enter" });
  await settled();
  fireEvent.keyDown(stage(), { key: "ArrowRight" });
  fireEvent.keyUp(stage(), { key: "ArrowRight" });
  await settled();
  fireEvent.change(bar.getByRole("combobox", { name: "What box A is linked to" }), { target: { value: "box B" } });
  await settled();
  fireEvent.change(bar.getByRole("combobox", { name: "What box A is linked to" }), { target: { value: "" } });
  await settled();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(within(screen.getByRole("list", { name: "The draft" })).getByText("Layout: 行が月、 列が店")).toBeDefined();
  fireEvent.change(layout, { target: { value: "  " } });
  fireEvent.blur(layout);
  await settled();
  expect(within(screen.getByRole("list", { name: "The draft" })).queryByText(/^Layout:/)).toBeNull();

  const laid = drawnAt(0.1, 0.1, { said: "表です", reshape: "行が月、 列が店" });
  const moved = { ...laid, at: [0.105, 0.1, 0.2, 0.2] };
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [laid, drawnAt(0.5, 0.5)] }],
    ["POST", { page: 1, boxes: [moved, drawnAt(0.5, 0.5)] }],
    ["POST", { page: 1, boxes: [{ ...moved, as: "on", to: "B" }, drawnAt(0.5, 0.5)] }],
    ["POST", { page: 1, boxes: [moved, drawnAt(0.5, 0.5)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.105, 0.1, { said: "表です" }), drawnAt(0.5, 0.5)] }],
  ]);
});

it("asks no layout of a box on a document that isn't slides, and sends on the one a box holds", async () => {
  await openWith([drawnAt(0.1, 0.1, { reshape: "行が月" })]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const bar = within(screen.getByRole("group", { name: "Box A" }));
  expect(bar.queryByRole("textbox", { name: "Layout of box A" })).toBeNull();
  fireEvent.change(bar.getByRole("combobox", { name: "Kind of box A" }), { target: { value: "table" } });
  await settled();
  expect(changes()).toEqual([["POST", { page: 1, boxes: [{ kind: "table", at: [0.1, 0.1, 0.2, 0.2], said: "", reshape: "行が月" }] }]]);
});

it("starts each box's note from its own, keeps it on leaving the field but not on Shift+Enter or an Enter that ends composing, and keeps how a box is linked when its link is dragged elsewhere", async () => {
  await openWith([drawnAt(0.5, 0.5, { as: "refer", to: 2 }), drawnAt(0.1, 0.1)]);
  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  const barB = within(screen.getByRole("group", { name: "Box B" }));
  expect(barB.queryByRole("combobox", { name: "What box B is to what it is linked to" })).toBeNull();
  const noteB = barB.getByRole("textbox", { name: "Note on box B" });
  fireEvent.change(noteB, { target: { value: "途中" } });
  fireEvent.keyDown(noteB, { key: "Enter", shiftKey: true });
  fireEvent.keyDown(noteB, { key: "Enter", isComposing: true });

  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const barA = within(screen.getByRole("group", { name: "Box A" }));
  const noteA = barA.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on box A" });
  expect(noteA.value).toBe("");
  expect(barA.getByRole<HTMLSelectElement>("combobox", { name: "What box A is to what it is linked to" }).value).toBe("refer");
  drag([150, 60], [100, 20], grip(0, "link"));
  await settled();
  fireEvent.change(noteA, { target: { value: "見出し" } });
  fireEvent.blur(noteA);
  await settled();

  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { as: "refer", to: 1, toArea: area1 }), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { as: "refer", to: 1, toArea: area1, said: "見出し" }), drawnAt(0.1, 0.1)] }],
  ]);
});

it("moves a box dragged while the note written in the bar is kept, and says so when a drag comes while that note is still being saved, until a box is drawn", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  const turnedAway = "That change wasn't made: another was still being saved. Do it again.";
  const tag = screen.getByRole("button", { name: "Box A, note" });
  const noteOnA = () => within(screen.getByRole("group", { name: "Box A" })).getByRole("textbox", { name: "Note on box A" });
  fireEvent.click(tag);

  noteOnA().focus();
  fireEvent.change(noteOnA(), { target: { value: "見出し" } });
  drag([110, 55], [130, 65], tag);
  expect(await screen.findByText(turnedAway)).toBeDefined();
  await settled();
  expect(screen.getByRole("status").textContent).toBe(turnedAway);
  expect(placeOf("Box A, note: 見出し")).toEqual(["50%", "50%", "20%", "20%"]);
  drag([150, 75], [190, 95]);
  // The click that ends the draw, as a browser sends it.
  fireEvent.click(stage());
  expect(await screen.findByRole("button", { name: "Box B, ?" })).toBeDefined();
  expect(screen.queryByText(turnedAway)).toBeNull();

  fireEvent.click(tag);
  noteOnA().focus();
  fireEvent.change(noteOnA(), { target: { value: "表題" } });
  fireEvent.pointerDown(tag, { button: 0, pointerId: 1, clientX: 110, clientY: 55 });
  await settled();
  fireEvent.pointerMove(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  fireEvent.pointerUp(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  await waitFor(() => {
    expect(changes()).toHaveLength(4);
  });

  const drawn = { kind: "?", at: [0.75, 0.75, 0.2, 0.2], said: "" };
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { said: "見出し" })] }],
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { said: "見出し" }), drawn] }],
    ["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { said: "表題" }), drawn] }],
    ["POST", { page: 1, boxes: [drawnAt(0.6, 0.6, { said: "表題" }), drawn] }],
  ]);
});

it("selects no box when a change is taken for one standing where a box was selected before another was taken out", async () => {
  await openWith([area2Note, drawnAt(0, 0.8), drawnAt(0.5, 0.8, { as: "on", to: 2 })]);
  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  const link = await screen.findByRole("button", { name: "Link from Box B to Area 2: a note on it" });
  await waitFor(() => {
    expect(screen.getByRole("button", { name: "Box A, note" }).hasAttribute("disabled")).toBe(false);
  });
  fireEvent.keyDown(link, { key: "Delete" });
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: /^Link from/ })).toBeNull();
  });
  expect(screen.queryByRole("group", { name: /^Box / })).toBeNull();
});

it("keeps the box selected when Escape is pressed on an area's tag", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.keyDown(screen.getByRole("button", { name: /^Area 1,/ }), { key: "Escape" });
  expect(screen.getByRole("group", { name: "Box A" })).toBeDefined();
});

/** What the app was asked to put in the draft right before its last send. */
function lastSent() {
  const asked = feedback.asked.filter((a) => a.method === "POST");
  expect(asked.at(-1)?.url).toBe("api/documents/7/feedback/send");
  return asked.at(-2)?.body;
}

async function send(count: number) {
  const button = await screen.findByRole("button", { name: `Send feedback (${String(count)})` });
  await waitFor(() => {
    expect(button.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(button);
  await screen.findByRole("button", { name: "Send feedback (0)" });
}

async function takeOut(where: string) {
  const button = await screen.findByRole("button", { name: `Take out ${where}` });
  await waitFor(() => {
    expect(button.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(button);
}

/** Opens page 1 after an earlier send of the first of sentAgain, as an app that carried nothing over left it. */
async function openSent() {
  feedback.kept.push({ id: 1, target: "p1 areas", reply: sentAgain[0]?.reply ?? {}, updatedAt: "2026-12-12T12:00:00Z", sent: { n: 1, at: "2026-12-12T12:00:00Z" } });
  feedback.next = 2;
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
}

// The Go server's test hands the same replies, sent-again.json, to the real CLI, one send after another.
it("sends a page's boxes sent before along with a new one, and leaves out those taken back", async () => {
  const [, drawnMore, oneBack, allBack, again] = sentAgain.map((step) => step.reply);
  await openSent();
  expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["B note", "C omit"]);

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box D" });
  await settled();
  fireEvent.change(screen.getByRole("combobox", { name: "What box D is linked to" }), { target: { value: "area 1" } });
  await settled();
  await send(5);
  expect(lastSent()).toEqual(drawnMore);

  await takeOut("p1 · Area 2 flow");
  await send(4);
  expect(lastSent()).toEqual(oneBack);

  for (const where of ["p1 · Box A note, referred to from Box B", "p1 · Box A omit", "p1 · Box A ?, a note on Area 1", "p1 · the whole page"]) await takeOut(where);
  expect(await screen.findByText("Takes back every note and box sent before")).toBeDefined();
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  await send(1);
  expect(lastSent()).toEqual(allBack);
  expect(screen.getByText(/Nothing is in the draft yet/)).toBeDefined();

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box A" });
  await send(1);
  expect(lastSent()).toEqual(again);
});

it("lists what was sent and still stands, counts it nowhere, and sends nothing while it stays as it was sent", async () => {
  await openSent();
  const sent = within(screen.getByRole("list", { name: "Sent before" }));
  expect(sent.getAllByRole("listitem")).toHaveLength(4);
  expect(sent.getAllByText("Sent")).toHaveLength(4);
  expect(screen.queryByRole("list", { name: "The draft" })).toBeNull();
  expect(screen.getByRole("tab", { name: /^Notes/ }).textContent).toBe("Notes0");
  expect(screen.getByRole("button", { name: "Send feedback (0)" }).hasAttribute("disabled")).toBe(true);

  // Drawn and taken out again: the page is as the last send left it, so the draft says nothing of it.
  drag([180, 90], [20, 80]);
  const bar = within(await screen.findByRole("group", { name: "Box D" }));
  expect(screen.queryByRole("list", { name: "Sent before" })).toBeNull();
  await settled();
  fireEvent.click(bar.getByRole("button", { name: "Take it out" }));
  expect(await screen.findByRole("list", { name: "Sent before" })).toBeDefined();
  expect(screen.getByRole("button", { name: "Send feedback (0)" })).toBeDefined();
  expect(changes().at(-1)).toBe("DELETE api/documents/7/feedback/2");
});

it("puts back what was sent when the taking back of all of it is taken out of the draft", async () => {
  feedback.kept.push({ id: 1, target: "p1 areas", reply: { page: 1, boxes: [area2Note] }, updatedAt: "2026-12-12T12:00:00Z", sent: { n: 1, at: "2026-12-12T12:00:00Z" } });
  feedback.next = 2;
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  await takeOut("p1 · Area 2 flow");
  await screen.findByRole("button", { name: "Take out p1 · the whole page" });
  await takeOut("p1 · the whole page");
  expect(within(await screen.findByRole("list", { name: "Sent before" })).getByText("線が抜けている")).toBeDefined();
  expect(feedback.kept).toHaveLength(1);
});

it("takes back what was sent on a page that isn't the one shown", async () => {
  feedback.kept.push({ id: 1, target: "p3 areas", reply: { page: 3, boxes: [drawnAt(0, 0), drawnAt(0.5, 0.5)] }, updatedAt: "2026-12-12T12:00:00Z", sent: { n: 1, at: "2026-12-12T12:00:00Z" } });
  feedback.next = 2;
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  await takeOut("p3 · Box A note");
  await screen.findByRole("list", { name: "The draft" });
  await takeOut("p3 · Box A note");
  await screen.findByText("Takes back every note and box sent before");
  expect(changes()).toEqual([
    ["POST", { page: 3, boxes: [drawnAt(0.5, 0.5)] }],
    ["POST", sentAgain[3] && { ...sentAgain[3].reply, page: 3 }],
  ]);
});

/** Opens page 1 with boxes sent on it, and the panel on the notes. */
async function openWithSent(boxes: object[], others: Kept[] = []) {
  const sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  feedback.kept.push({ id: 1, target: "p1 areas", reply: { page: 1, boxes }, updatedAt: sent.at, sent }, ...others);
  feedback.next = 10;
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
}

it("takes back the last box sent with Take it out on the page, and says there why it couldn't", async () => {
  await openWithSent([drawnAt(0.5, 0.5)]);
  const takeItOut = async () => {
    fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
    fireEvent.click(within(await screen.findByRole("group", { name: "Box A" })).getByRole("button", { name: "Take it out" }));
  };
  feedback.refuseSave = "the disk is full";
  await takeItOut();
  const said = await screen.findByText(/the disk is full/);
  expect(screen.getByRole("region", { name: "Page" }).contains(said)).toBe(true);

  await takeOut("p1 · Box A note");
  expect(screen.getByRole("region", { name: "Page" }).contains(await screen.findByRole("alert"))).toBe(false);

  feedback.refuseSave = null;
  await takeItOut();
  expect(await screen.findByText("Takes back every note and box sent before")).toBeDefined();
});

it("starts the note on an area from the one sent, and shows no answer sent to a doubt as in the draft", async () => {
  const sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  await openWithSent([area2Note], [{ id: 2, target: "p1 doubt flow-2-n2", reply: { page: 1, id: "flow-2-n2", answer: "2" }, updatedAt: sent.at, sent }]);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  expect((await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" })).value).toBe("線が抜けている");
  fireEvent.click(screen.getByRole("tab", { name: /^Doubts/ }));
  expect(screen.getByText("Nothing for this doubt is in the draft.")).toBeDefined();
});

it("lists the draft over what was sent on other pages, each by its own tag", async () => {
  const sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  await openWithSent([area2Note], [{ id: 2, target: "p3 areas", reply: { page: 3, boxes: [drawnAt(0, 0)] }, updatedAt: sent.at, sent }]);
  await takeOut("p1 · Area 2 flow");
  await screen.findByRole("list", { name: "The draft" });
  const tags = screen.getAllByRole("list").filter((list) => ["The draft", "Sent before"].includes(list.getAttribute("aria-label") ?? ""));
  expect(tags.map((list) => [list.getAttribute("aria-label"), within(list).getByText(/^(Draft|Sent)$/).textContent])).toEqual([
    ["The draft", "Draft"],
    ["Sent before", "Sent"],
  ]);
});

it("shows a link to an area numbered anew by the number it has now, and one to an area that is gone as gone, and keeps the area through a change", async () => {
  const moved = drawnAt(0.5, 0.5, { as: "on", to: 1, toArea: area2 });
  const gone = drawnAt(0.1, 0.1, { as: "refer", to: 2, toArea: { kind: "text", box: [60, 20, 30, 25] } });
  await openWithSent([moved, gone]);
  expect(screen.getAllByRole("button", { name: /^Link from/ }).map((b) => b.getAttribute("aria-label"))).toEqual(["Link from Box A to Area 2: a note on it"]);
  expect(screen.getByRole("button", { name: "Take out p1 · Box A note, a note on Area 2" })).toBeDefined();
  expect(screen.getByRole("button", { name: "Take out p1 · Box B note, referred to from Area 2, not on the page now" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Box B, note" }));
  const links = screen.getByRole<HTMLSelectElement>("combobox", { name: "What box B is linked to" });
  expect(links.selectedOptions[0]?.text).toBe("Linked to Area 2, not on the page now");
  fireEvent.change(screen.getByRole("combobox", { name: "What box B is to what it is linked to" }), { target: { value: "on" } });
  await settled();
  fireEvent.change(links, { target: { value: "area 2" } });
  await settled();
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [moved, { ...gone, as: "on" }] }],
    ["POST", { page: 1, boxes: [moved, { ...gone, as: "on", toArea: area2 }] }],
  ]);
});

it("takes out only the box asked for after a send whose answer was lost", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  // The app records the send; the screen isn't told.
  for (const kept of feedback.kept) kept.sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box B" });
  await settled();
  expect(screen.getAllByRole("button", { name: /^Take out p1/ }).map((b) => b.getAttribute("aria-label"))).toEqual(["Take out p1 · Box A note", "Take out p1 · Box B ?"]);
  await takeOut("p1 · Box A note");
  await send(1);
  expect(lastSent()).toEqual({ page: 1, boxes: [{ kind: "?", at: [0.1, 0.8, 0.8, 0.1], said: "" }] });
});

it("carries a box that gives an area another kind through a send, a link to it, a change and its taking back", async () => {
  const titled = { ...area2Note, kind: "title" };
  await openWithSent([drawnAt(0.5, 0.5), titled]);
  expect(screen.getByRole("button", { name: "Take out p1 · Area 2 as title" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  fireEvent.change(screen.getByRole("combobox", { name: "What box A is linked to" }), { target: { value: "box B" } });
  await settled();
  expect(screen.getByRole("button", { name: "Link from Box A to Area 2 as title: a note on it" })).toBeDefined();
  await send(2);
  expect(lastSent()).toEqual({ page: 1, boxes: [drawnAt(0.5, 0.5, { as: "on", to: "B" }), titled] });

  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  fireEvent.change(await screen.findByRole("textbox", { name: "Note on p1 · Area 2 flow" }), { target: { value: "見出しにする" } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await send(2);
  expect(lastSent()).toEqual({ page: 1, boxes: [drawnAt(0.5, 0.5, { as: "on", to: "B" }), { ...titled, said: "見出しにする" }] });

  await takeOut("p1 · Area 2 as title");
  await send(1);
  expect(lastSent()).toEqual({ page: 1, boxes: [drawnAt(0.5, 0.5)] });
});

it("keeps the words being written of an area through a send, a save refused, and the page going back to what was sent", async () => {
  await openWith([area2Note]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const form = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  const write = (text: string) => {
    fireEvent.change(form(), { target: { value: text } });
  };
  const change = async () => {
    const button = screen.getByRole("button", { name: "Change it in the draft" });
    await waitFor(() => {
      expect(button.hasAttribute("disabled")).toBe(false);
    });
    fireEvent.click(button);
  };
  write("書きかけ");
  await send(1);
  expect(form().value).toBe("書きかけ");

  feedback.refuseSave = "the disk is full";
  await change();
  await screen.findByText(/the disk is full/);
  expect(form().value).toBe("書きかけ");

  feedback.refuseSave = null;
  await change();
  await screen.findByRole("button", { name: "Send feedback (1)" });
  // Back to the words last sent, which takes the page out of the draft.
  write(area2Note.said);
  await change();
  await screen.findByRole("button", { name: "Send feedback (0)" });
  expect(feedback.kept.map((k) => k.sent?.n)).toEqual([1]);
  expect(form().value).toBe(area2Note.said);
  expect(screen.queryByText(/another note on this area/)).toBeNull();
});

it("lets nothing be changed or sent when what was sent can't be read again after a send whose answer was lost, and keeps the words being written", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  for (const kept of feedback.kept) kept.sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  feedback.refuseRead = true;
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  fireEvent.change(screen.getByRole("textbox", { name: "Note on p1 · Area 2 flow" }), { target: { value: "書きかけ" } });
  drag([180, 90], [20, 80]);
  expect(await screen.findByText(/The app couldn't read this document/)).toBeDefined();
  expect(feedback.kept.at(-1)?.reply.boxes).toHaveLength(2);
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" }).value).toBe("書きかけ");
  expect(screen.getByRole("button", { name: /^Send feedback/ }).hasAttribute("disabled")).toBe(true);
});

it("says beside a box sent before that no area is there now, apart from an area it is linked to that is gone, and carries it on", async () => {
  // Over where an area was when it was sent, as the area it is linked to was elsewhere: neither is on the page now.
  const onNone = { kind: "note", at: [0.6, 0.6, 0.3, 0.3], said: "消えた表", as: "on", to: 3, toArea: { kind: "table", box: [60, 30, 30, 15] } };
  await openWithSent([area2Note, onNone]);
  const texts = (list: string) => within(screen.getByRole("list", { name: list })).getAllByRole("listitem").map((item) => item.textContent);
  const gone = "p1 · Box B note, a note on Area 3, not on the page now消えた表No area here now";
  expect(texts("Sent before")).toEqual(["p1 · Area 2 flow線が抜けているSentTake out", `${gone}SentTake out`]);

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box C" });
  await settled();
  expect(texts("The draft")).toEqual(["p1 · Area 2 flow線が抜けているDraftTake out", `${gone}DraftTake out`, "p1 · Box C ?DraftTake out"]);
  expect(changes()).toEqual([["POST", { page: 1, boxes: [area2Note, onNone, { kind: "?", at: [0.1, 0.8, 0.8, 0.1], said: "" }] }]]);
});

/** The field over the page for words about the whole of it, while no box is selected. */
const pageField = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Words about the whole page" });

function writeOfPage(text: string) {
  fireEvent.change(pageField(), { target: { value: text } });
}

/** Puts what is in the field in the draft, with its button once it can be. */
async function addWords() {
  const button = screen.getByRole("button", { name: /in the draft: words about the whole page$|to the draft: words about the whole page$/ });
  await waitFor(() => {
    expect(button.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(button);
}

/** Takes back all the boxes, answering the dialog, which says it as said. */
async function takeBackAll(said: string) {
  fireEvent.click(screen.getByRole("button", { name: "Take back all…" }));
  const dialog = within(screen.getByRole("dialog", { name: "Take back all" }));
  expect(dialog.getByText(`Take back ${said} on this page?`)).toBeDefined();
  const yes = dialog.getByRole("button", { name: `Take back ${said}` });
  await waitFor(() => {
    expect(yes.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(yes);
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: "Take back all…" })).toBeNull();
  });
}

/** Lets all the app was asked be answered. */
async function answered() {
  await act(() => new Promise((resolve) => setTimeout(resolve, 20)));
}

const letGo = () => fireEvent.keyDown(stage(), { key: "Escape" });

// The Go server's test hands the same replies, page-words.json, to the real CLI, one send after another.
it("sends words about the whole page alone, with boxes, after the boxes are taken back, and tells them from its own", async () => {
  const [alone, withBoxes, boxesBack, allBack, anew, sameWords, sameAlone] = pageWords.map((step) => step.reply);
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  writeOfPage(` ${alone?.said ?? ""}\n`);
  await addWords();
  await send(1);
  expect(lastSent()).toEqual(alone);
  expect(within(screen.getByRole("list", { name: "Sent before" })).getByText(alone?.said ?? "")).toBeDefined();

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box A" });
  await settled();
  letGo();
  expect(pageField().value).toBe(alone?.said);
  drag([120, 50], [180, 70]);
  await screen.findByRole("group", { name: "Box B" });
  await send(3);
  expect(lastSent()).toEqual(withBoxes);

  await takeBackAll("2 boxes");
  await send(1);
  expect(lastSent()).toEqual(boxesBack);

  await takeOut("p1 · the whole page");
  await screen.findByText("Takes back every note and box sent before");
  await send(1);
  expect(lastSent()).toEqual(allBack);

  // The words taken out are still in the field, and go nowhere by themselves.
  expect(pageField().value).toBe(alone?.said);
  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box A" });
  await send(1);
  expect(lastSent()).toEqual(anew);

  letGo();
  writeOfPage(allBack?.said ?? "");
  await addWords();
  await send(2);
  expect(lastSent()).toEqual(sameWords);
  await takeBackAll("1 box");
  await send(1);
  expect(lastSent()).toEqual(sameAlone);
  expect(within(screen.getByRole("list", { name: "Sent before" })).getByText(allBack?.said ?? "")).toBeDefined();
  expect(screen.queryByText("Takes back every note and box sent before")).toBeNull();
});

it("takes back every box and note on the page, sent ones too, only once the person says so, and leaves the rest", async () => {
  const sent = { n: 1, at: "2026-12-12T12:00:00Z" };
  const doubted = { id: 2, target: "p1 doubt flow-2-n2", reply: { page: 1, id: "flow-2-n2", answer: "2" }, updatedAt: sent.at, sent: null };
  const onFlow = { id: 3, target: "p1 flow 2", reply: { page: 1, flow: 2, said: "矢印が逆" }, updatedAt: sent.at, sent: null };
  const elsewhere = { id: 4, target: "p3 areas", reply: { page: 3, boxes: [drawnAt(0, 0)] }, updatedAt: sent.at, sent };
  await openWithSent([area2Note, drawnAt(0.5, 0.5), drawnAt(0.7, 0.1)], [doubted, onFlow, elsewhere]);

  fireEvent.click(screen.getByRole("button", { name: "Take back all…" }));
  const dialog = screen.getByRole("dialog", { name: "Take back all" });
  expect(within(dialog).getByText(/words about the whole page stay, and so do answers and notes on doubts and flows/)).toBeDefined();
  fireEvent.click(within(dialog).getByRole("button", { name: "Keep them" }));
  expect(dialog.hasAttribute("open")).toBe(false);
  expect(changes()).toEqual([]);

  await takeBackAll("2 boxes and 1 note");
  expect(changes()).toEqual([["POST", sentAgain[3]?.reply]]);
  expect(screen.getAllByRole("button", { name: /^Take out / }).map((b) => b.getAttribute("aria-label"))).toEqual([
    "Take out p1 · doubt flow-2-n2",
    "Take out p1 · flow 2",
    "Take out p1 · the whole page",
    "Take out p3 · Box A note",
  ]);
});

it("keeps reading in the order of the boxes through words about the page and a send, and lets it go with the boxes taken back", async () => {
  const two = [drawnAt(0, 0.8), drawnAt(0.4, 0.8)];
  await openWith(two);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  fireEvent.click(orderOf());
  await waitFor(() => {
    expect([orderOf().checked, orderOf().disabled]).toEqual([true, false]);
  });
  writeOfPage("この順に読む");
  await addWords();
  await send(3);
  expect(lastSent()).toEqual({ page: 1, boxes: two, said: "この順に読む", ordered: true });
  expect(orderOf().checked).toBe(true);

  await takeBackAll("2 boxes");
  expect(changes().at(-1)).toEqual(["POST", { page: 1, boxes: [], said: "この順に読む", takenBack: false }]);
  expect([orderOf().checked, orderOf().disabled]).toEqual([false, true]);
});

it("keeps a note on a flow that was read in a reply of its own, apart from the boxes carried over a send, and sends it once", async () => {
  readFlow();
  const onPage3 = { id: 5, target: "p3 flow 2", reply: { page: 3, flow: 2, said: "三ページ目" }, updatedAt: "2026-12-12T12:00:00Z", sent: null };
  await openWithSent([area2Note], [onPage3]);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  expect([note.value, note.placeholder]).toEqual(["", "What was read wrong in the flow. To divide it otherwise, draw a box on the page"]);
  fireEvent.change(note, { target: { value: "矢印が逆" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  await screen.findByText("p1 · flow 2");
  await send(2);
  expect(lastSent()).toEqual({ page: 1, flow: 2, said: "矢印が逆" });
  // The note sent stands in the field, so it isn't offered to the draft again.
  await answered();
  expect(note.value).toBe("矢印が逆");
  expect(screen.getByRole("button", { name: "Change it in the draft" }).hasAttribute("disabled")).toBe(true);

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box B" });
  await send(2);
  expect(changes().slice(-2)).toEqual([
    ["POST", { page: 1, boxes: [area2Note, { kind: "?", at: [0.1, 0.8, 0.8, 0.1], said: "" }] }],
    "POST api/documents/7/feedback/send",
  ]);
  expect(changes().filter((c) => JSON.stringify(c).includes("矢印が逆"))).toHaveLength(1);
});

it("shows the later of two notes sent on a flow, the draft's over them, and takes the draft's out when the words sent are written back", async () => {
  readFlow();
  const sentOn = (id: number, flow: number, said: string, n: number): Kept => ({ id, target: `p1 flow ${String(flow)}`, reply: { page: 1, flow, said }, updatedAt: "2026-12-12T12:00:00Z", sent: { n, at: "2026-12-12T12:00:00Z" } });
  await openWithSent([area2Note], [sentOn(2, 2, "最初", 1), sentOn(3, 2, "A", 2), sentOn(4, 1, "別のフロー", 3)]);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2/ }));
  const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Note on p1 · Area 2 flow" });
  expect(note.value).toBe("A");
  const write = async (words: string) => {
    fireEvent.change(note, { target: { value: words } });
    const change = screen.getByRole("button", { name: "Change it in the draft" });
    await waitFor(() => {
      expect(change.hasAttribute("disabled")).toBe(false);
    });
    fireEvent.click(change);
    await answered();
    expect(note.value).toBe(words);
  };
  await write("B");
  await write("A");
  expect(feedback.kept.filter((k) => k.sent === null)).toEqual([]);
  // A draft the app no longer holds can't be taken out: the panel says why.
  await write("B");
  feedback.kept = feedback.kept.filter((k) => k.sent !== null);
  await write("A");
  const said = await screen.findByRole("alert");
  expect(screen.getByRole("tabpanel").contains(said)).toBe(true);
  expect(changes()).toEqual([
    ["POST", { page: 1, flow: 2, said: "B" }],
    "DELETE api/documents/7/feedback/10",
    ["POST", { page: 1, flow: 2, said: "B" }],
    "DELETE api/documents/7/feedback/11",
  ]);
});

it("offers reading in the order of the boxes on a built page only, unticked until it is said, and only with two boxes", async () => {
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect([orderOf().checked, orderOf().disabled]).toEqual([false, true]);
  expect(screen.getByText(/needs two boxes or more$/)).toBeDefined();
  cleanup();
  open("/TOKEN/documents/7?page=2");
  fireEvent.click(await screen.findByRole("tab", { name: /^Notes/ }));
  await answered();
  expect(screen.queryByRole("checkbox", { name: /in the order of its boxes/ })).toBeNull();
});

it("says in the panel, not over the page, why a note on a flow or an area, or the order, wasn't kept, and keeps the words", async () => {
  readFlow();
  await openWith([drawnAt(0, 0.8), drawnAt(0.4, 0.8)]);
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  feedback.refuseSave = "the disk is full";
  const inPanel = async () => {
    const said = await screen.findByRole("alert");
    expect(said.textContent).toMatch(/the disk is full/);
    expect(screen.getByRole("region", { name: "Page" }).contains(said)).toBe(false);
    expect(screen.getByRole("tabpanel").contains(said)).toBe(true);
  };
  for (const [area, name] of [[2, "Note on p1 · Area 2 flow"], [1, "Note on p1 · Area 1 title"]] as const) {
    fireEvent.click(screen.getByRole("button", { name: new RegExp(`^Area ${String(area)}`) }));
    const note = await screen.findByRole<HTMLTextAreaElement>("textbox", { name });
    fireEvent.change(note, { target: { value: "書いた言葉" } });
    fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
    await inPanel();
    expect(note.value).toBe("書いた言葉");
  }
  fireEvent.click(orderOf());
  await inPanel();
  await waitFor(() => {
    expect(orderOf().checked).toBe(false);
  });
});

it("says over the page why the boxes couldn't be taken back or the words kept, and loses neither", async () => {
  await openWithSent([drawnAt(0.5, 0.5)]);
  feedback.refuseSave = "the disk is full";
  writeOfPage("この二つは一つ");
  fireEvent.keyDown(pageField(), { key: "Enter" });
  const said = await screen.findByText(/the disk is full/);
  expect(screen.getByRole("region", { name: "Page" }).contains(said)).toBe(true);
  expect(pageField().value).toBe("この二つは一つ");

  fireEvent.click(screen.getByRole("button", { name: "Take back all…" }));
  fireEvent.click(screen.getByRole("button", { name: "Take back 1 box" }));
  expect(window.document.querySelector("dialog")?.open).toBe(false);
  await answered();
  expect(changes()).toHaveLength(2);
  expect(screen.getByRole("region", { name: "Page" }).contains(screen.getByText(/the disk is full/))).toBe(true);
  expect(screen.getByRole("button", { name: "Box A, note" })).toBeDefined();
  expect(pageField().value).toBe("この二つは一つ");
});

it("keeps the words being written of the page while a box is drawn and selected, and through a send, and adds them with Enter alone", async () => {
  await openWith();
  writeOfPage("この二つは");
  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box A" });
  await settled();
  expect(screen.queryByRole("textbox", { name: "Words about the whole page" })).toBeNull();
  await send(1);
  letGo();
  expect(pageField().value).toBe("この二つは");
  expect(lastSent()).not.toHaveProperty("said");

  // True: the key is left to do what it does in a field.
  for (const key of [{ key: "Enter", shiftKey: true }, { key: "Enter", isComposing: true }, { key: "a" }]) expect(fireEvent.keyDown(pageField(), key)).toBe(true);
  await answered();
  expect(changes()).toHaveLength(2);
  expect(fireEvent.keyDown(pageField(), { key: "Enter" })).toBe(false);
  expect(await screen.findByRole("button", { name: "Send feedback (2)" })).toBeDefined();
  expect(feedback.kept.at(-1)?.reply.said).toBe("この二つは");
  // What is kept already is not put again.
  fireEvent.keyDown(pageField(), { key: "Enter" });
  await answered();
  expect(changes()).toHaveLength(3);
});

it("shows the words of the page that changing them would replace, when the draft goes back to those sent under words being written", async () => {
  feedback.kept.push(
    { id: 1, target: "p1 areas", reply: { page: 1, boxes: [area2Note], said: "送った言葉" }, updatedAt: "2026-12-12T12:00:00Z", sent: { n: 1, at: "2026-12-12T12:00:00Z" } },
    { id: 2, target: "p1 areas", reply: { ...sentAgain[3]?.reply }, updatedAt: "2026-12-12T12:00:00Z", sent: null },
  );
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  writeOfPage("書きかけ");
  await takeOut("p1 · the whole page");
  expect(await screen.findByText("The draft now holds other words about the whole page, and changing them replaces these: 送った言葉")).toBeDefined();
  expect(pageField().value).toBe("書きかけ");
});

it("opens the dialog on the click that leaves a box's note, and takes the box back once the note is saved", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const note = screen.getByRole("textbox", { name: "Note on box A" });
  fireEvent.change(note, { target: { value: "表" } });
  fireEvent.blur(note);
  fireEvent.click(screen.getByRole("button", { name: "Take back all…" }));
  const yes = screen.getByRole("button", { name: "Take back 1 box" });
  expect(yes.hasAttribute("disabled")).toBe(true);
  await waitFor(() => {
    expect(yes.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(yes);
  expect(await screen.findByRole("button", { name: "Send feedback (0)" })).toBeDefined();
  expect(changes()).toHaveLength(2);
  expect(pageField().value).toBe("");
});

it("offers to add or change words of the page only when there is something to, and loses no space typed at their end", async () => {
  await openWith([area2Note]);
  const button = () => screen.getByRole("button", { name: /: words about the whole page$/ });
  expect([button().textContent, button().hasAttribute("disabled")]).toEqual(["Add to the draft", true]);
  writeOfPage("二つは ");
  expect(pageField().value).toBe("二つは ");
  expect(button().hasAttribute("disabled")).toBe(false);
  // Handled here: a browser would otherwise load the page anew.
  expect(fireEvent.submit(button().closest("form") ?? button())).toBe(false);
  expect(button().hasAttribute("disabled")).toBe(true);
  await answered();
  expect([button().textContent, button().hasAttribute("disabled"), pageField().value]).toEqual(["Change it in the draft", true, "二つは"]);
  expect(button().getAttribute("aria-label")).toBe("Change it in the draft: words about the whole page");
});

it("adds no words of the page while a box's note is being saved, which would put the note back", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  writeOfPage("この二つは一つ");
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const note = screen.getByRole("textbox", { name: "Note on box A" });
  fireEvent.change(note, { target: { value: "表" } });
  fireEvent.blur(note);
  letGo();
  fireEvent.keyDown(pageField(), { key: "Enter" });
  await answered();
  expect(changes()).toEqual([["POST", { page: 1, boxes: [drawnAt(0.5, 0.5, { said: "表" })] }]]);
  expect(pageField().value).toBe("この二つは一つ");
});

it("leaves the field for the page to the person who went to it while a box was being saved", async () => {
  await openWith();
  drag([180, 90], [20, 80]);
  fireEvent.focus(pageField());
  writeOfPage("この二");
  await answered();
  expect(screen.getByRole("button", { name: "Box A, ?" }).getAttribute("aria-pressed")).toBe("false");
  expect(pageField().value).toBe("この二");
  drag([120, 50], [180, 70]);
  expect(await screen.findByRole("group", { name: "Box B" })).toBeDefined();

  // Again, as often as the person goes to it.
  await settled();
  letGo();
  drag([10, 10], [60, 40]);
  fireEvent.focus(pageField());
  writeOfPage("この二つは");
  await answered();
  expect(pageField().value).toBe("この二つは");
});

it("keeps a box selected, and what is written of it, when taking all back is refused, and lets go of it once it is taken", async () => {
  await openWithSent([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  const note = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Note on box A" });
  feedback.refuseSave = "the disk is full";
  note().focus();
  fireEvent.change(note(), { target: { value: "書きかけ" } });
  // Turned away, as leaving the note has it saved.
  drag([110, 55], [130, 65], screen.getByRole("button", { name: "Box A, note" }));
  expect(await screen.findByText(/^That change wasn't made/)).toBeDefined();
  await answered();
  fireEvent.click(screen.getByRole("button", { name: "Take back all…" }));
  fireEvent.click(screen.getByRole("button", { name: "Take back 1 box" }));
  await answered();
  expect(note().value).toBe("書きかけ");
  expect(screen.getByText(/^That change wasn't made/)).toBeDefined();

  feedback.refuseSave = null;
  await takeBackAll("1 box");
  expect(await screen.findByText(/^Drag over the page to draw a box/)).toBeDefined();
  // Back as it was sent, the box isn't selected.
  await takeOut("p1 · the whole page");
  expect((await screen.findByRole("button", { name: "Box A, note" })).getAttribute("aria-pressed")).toBe("false");
});

it("offers neither words nor taking back on a page without a picture", async () => {
  const [status, page] = answers["api/documents/7/pages/1"] ?? [200, {}];
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), picture: false }];
  try {
    feedback.kept.push({ id: 1, target: "p1 areas", reply: { page: 1, boxes: [area2Note] }, updatedAt: "2026-12-12T12:00:00Z", sent: null });
    open("/TOKEN/documents/7?page=1");
    await screen.findByText(/This page has no picture/);
    await screen.findByRole("button", { name: "Send feedback (1)" });
    expect(screen.queryByRole("button", { name: "Take back all…" })).toBeNull();
    expect(screen.queryByRole("textbox", { name: "Words about the whole page" })).toBeNull();
  } finally {
    answers["api/documents/7/pages/1"] = [status, page];
  }
});

/** Chooses the kind of area n in the bar over the page, once it can be changed. */
async function giveKind(n: number, kind: string) {
  const list = await screen.findByRole<HTMLSelectElement>("combobox", { name: `Kind of area ${String(n)}` });
  await waitFor(() => {
    expect(list.disabled).toBe(false);
  });
  fireEvent.change(list, { target: { value: kind } });
}

// The Go server's test hands the same replies, area-kind.json, to the real CLI, one send after another.
it("gives a selected area another kind as one box over it, which carries, takes the area's note, goes back, and is taken back", async () => {
  const [given, carried, noted, back, again, allBack] = areaKindSteps.map((step) => step.reply);
  await openWith();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(screen.queryByRole("combobox", { name: /^Kind of area/ })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const list = screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 2" });
  expect(list.value).toBe("flow");
  expect(list.selectedOptions[0]?.text).toBe("flow (as built)");
  expect(screen.getByRole("textbox", { name: "Note on area 2" })).toBeDefined();
  await giveKind(2, "figure");
  await send(1);
  expect(lastSent()).toEqual(given);
  expect(within(screen.getByRole("list", { name: "Sent before" })).getByText("p1 · Area 2 as figure")).toBeDefined();
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 2" }).value).toBe("figure");

  drag([180, 90], [20, 80]);
  await screen.findByRole("group", { name: "Box B" });
  await settled();
  letGo();
  await send(2);
  expect(lastSent()).toEqual(carried);

  fireEvent.change(await screen.findByRole("textbox", { name: "Note on p1 · Area 2 flow" }), { target: { value: noted?.boxes[0]?.said } });
  fireEvent.click(screen.getByRole("button", { name: "Change it in the draft" }));
  await send(2);
  expect(lastSent()).toEqual(noted);

  await giveKind(2, "flow");
  await send(2);
  expect(lastSent()).toEqual(back);
  await giveKind(2, "table");
  await send(2);
  expect(lastSent()).toEqual(again);
  expect(within(screen.getByRole("list", { name: "Sent before" })).getByText("p1 · Area 2 as table")).toBeDefined();

  await takeBackAll("1 box and 1 note");
  await send(1);
  expect(lastSent()).toEqual(allBack);
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 2" }).value).toBe("flow");
});

it("takes the box out when the area is given its own kind back with nothing written, and from the list", async () => {
  await openWith();
  fireEvent.click(screen.getByRole("button", { name: /^Area 1,/ }));
  await giveKind(1, "text");
  await giveKind(1, "title");
  await answered();
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(screen.queryByText("p1 · Area 1 as text")).toBeNull();
  await giveKind(1, "omit");
  await screen.findByText("p1 · Area 1 as omit");
  await takeOut("p1 · Area 1 as omit");
  await answered();
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 1" }).value).toBe("title");
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [{ kind: "text", at: [0.1, 0.1, 0.8, 0.2], said: "" }] }],
    "DELETE api/documents/7/feedback/1",
    ["POST", { page: 1, boxes: [{ kind: "omit", at: [0.1, 0.1, 0.8, 0.2], said: "" }] }],
    "DELETE api/documents/7/feedback/2",
  ]);
});

/** Page 1 with these areas after its own, until the test ends. */
function withAreas(...more: object[]) {
  const [status, page] = page1;
  const { areas } = page as { areas: object[] };
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), areas: [...areas, ...more] }];
}

it("offers no kind for an area while a drawn box is selected, for one that shares its place with another, or for one with no size", async () => {
  withAreas({ n: 3, kind: "text", label: "", box: [10, 5, 80, 10], pageMdLines: null, flow: false, omitted: false }, { n: 4, kind: "note", label: "", box: [10, 60, 0, 10], pageMdLines: null, flow: false, omitted: false });
  await openWith([drawnAt(0.5, 0.5)]);
  expect(screen.getByText("Drag over the page to draw a box; click an area to select it, change its kind or write a note on it.")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  const offered = [...screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 2" }).options].map((o) => o.value);
  expect(offered).toContain("omit");
  expect(offered).not.toContain("?");
  fireEvent.click(screen.getByRole("button", { name: "Box A, note" }));
  expect(screen.queryByRole("combobox", { name: /^Kind of area/ })).toBeNull();
  letGo();
  fireEvent.click(screen.getByRole("button", { name: /^Area 1,/ }));
  expect(within(screen.getByRole("group", { name: "Area 1" })).getByText("shares its place with another area: draw a box to give it a kind")).toBeDefined();
  expect(screen.queryByRole("combobox", { name: /^Kind of area/ })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: /^Area 4,/ }));
  expect(screen.queryByRole("group", { name: "Area 4" })).toBeNull();
  expect(changes()).toEqual([]);
});

it("gives no area a kind while a change is being saved, or on a full page but to an area that has a box", async () => {
  const boxes = Array.from({ length: 51 }, (_, i) => ({ kind: "note", at: [(i % 10) / 10, 0.9 + Math.floor(i / 10) / 100, 0.05, 0.005], said: "" }));
  await openWith([...boxes, { kind: "title", at: [0.1, 0.1, 0.8, 0.2], said: "" }]);
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 2" }).disabled).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: /^Area 1,/ }));
  await giveKind(1, "text");
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 1" }).disabled).toBe(true);
  await answered();
  expect(changes()).toEqual([["POST", { page: 1, boxes: [...boxes, { kind: "text", at: [0.1, 0.1, 0.8, 0.2], said: "" }] }]]);
});

it("says a kind the app refused over the page, and leaves the area's kind", async () => {
  await openWith();
  feedback.refuseSave = "the app is down";
  fireEvent.click(screen.getByRole("button", { name: /^Area 1,/ }));
  await giveKind(1, "text");
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  expect(await within(screen.getByRole("region", { name: "Page" })).findByText("Couldn't save it: the app is down.")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Kind of area 1" }).value).toBe("title");
});
