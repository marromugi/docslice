// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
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

type Kept = { id: number; target: string; reply: Record<string, unknown>; updatedAt: string; sent: { n: number; at: string } | null };

/** The app's feedback routes for document 7, as PR #80 says they answer: what the draft holds, and what was asked. */
const feedback = {
  kept: [] as Kept[],
  sends: [] as { n: number; at: string; file: string; line: string }[],
  next: 1,
  /** What the app says when it refuses to save, or to send; null to do it. */
  refuseSave: null as string | null,
  refuseSend: null as string | null,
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
  Object.assign(feedback, { kept: [], sends: [], next: 1, refuseSave: null, refuseSend: null, asked: [] });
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

it("puts a note on the selected area in the page's areas reply, as a box placed as the area is, and takes it out", async () => {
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
  expect(draft.getByText("p1 · Area 2 flow")).toBeDefined();
  expect(screen.getByRole("button", { name: "Change it in the draft" }).hasAttribute("disabled")).toBe(true);

  fireEvent.click(screen.getByRole("button", { name: /^Area 1/ }));
  fireEvent.change(await screen.findByRole("textbox", { name: "Note on p1 · Area 1 title" }), { target: { value: "見出し" } });
  fireEvent.click(screen.getByRole("button", { name: "Add to the draft" }));
  expect(await draft.findByText("p1 · Area 1 title")).toBeDefined();
  expect(screen.getByRole("tab", { name: /^Notes/ }).textContent).toBe("Notes2");

  fireEvent.click(draft.getByRole("button", { name: "Take out p1 · Area 2 flow" }));
  await waitFor(() => {
    expect(draft.queryByText("p1 · Area 2 flow")).toBeNull();
  });
  fireEvent.click(draft.getByRole("button", { name: "Take out p1 · Area 1 title" }));
  expect(await screen.findByText(/Nothing is in the draft yet/)).toBeDefined();

  // The boxes [10, 20, 40, 25] and [10, 5, 80, 10] on a page 100 x 50.
  const area2 = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
  const area1 = { kind: "title", at: [0.1, 0.1, 0.8, 0.2], said: "見出し" };
  expect(changes()).toEqual([
    ["POST", { page: 1, boxes: [area2] }],
    ["POST", { page: 1, boxes: [area2, area1] }],
    ["POST", { page: 1, boxes: [area1] }],
    "DELETE api/documents/7/feedback/1",
  ]);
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
