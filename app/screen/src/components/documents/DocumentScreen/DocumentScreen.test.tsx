// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "@/App";

const document = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "", kept: true, createdAt: "2026-12-12T10:00:00Z" };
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
      handEdited: false, textCheck: null,
    },
  ],
  "api/documents/7/pages/2": [
    200,
    { n: 2, built: false, chartOnly: false, picture: false, linesKept: false, size: null, areas: null, doubts: null, pageMdLinesInNoArea: null, markdown: null, markdownMark: null, handEdited: false, textCheck: null },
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
      handEdited: false, textCheck: null,
    },
  ],
  "api/documents/7/pages/4": [500, "the page could not be read from the WORK folder; if build is running, ask again"],
};

const page1: [number, unknown] = answers["api/documents/7/pages/1"] ?? [404, null];
const book: [number, unknown] = answers["api/documents/7"] ?? [404, null];

type Kept = { id: number; target: string; reply: Record<string, unknown>; updatedAt: string };

/** The app's feedback routes for document 7: what the draft holds, and what was asked. */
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
  if (reply.boxes !== undefined) return `${page} words`;
  return `${page} doubt ${String(reply.id)}`;
}

function answerFeedback(url: string, method: string, body: unknown): [number, unknown] {
  feedback.asked.push({ method, url, body });
  const draft = feedback.kept;
  if (method === "GET" && feedback.refuseRead) return [500, "the disk is full"];
  if (method === "GET") return [200, { replies: feedback.kept, sends: feedback.sends }];
  if (method === "DELETE") {
    const id = Number(url.split("/").at(-1));
    if (!draft.some((k) => k.id === id)) return [404, "the draft has no such reply"];
    feedback.kept = feedback.kept.filter((k) => k.id !== id);
    return [204, null];
  }
  if (url.endsWith("/send")) {
    if (feedback.refuseSend !== null) return [409, feedback.refuseSend];
    if (draft.length === 0) return [409, "the draft is empty: there is nothing to send"];
    const send = { n: feedback.sends.length + 1, at: "2026-12-12T13:00:00Z", file: "/d/work/sent/replies-1.json", line: "/docslice:slice /d/book.xlsx /d/work 画面から送った指摘 /d/work/sent/replies-1.json を docslice answer --from で取り込む" };
    feedback.sends.push(send);
    feedback.kept = [];
    return [201, { send, replies: draft.map((k) => ({ ...k, sent: { n: send.n, at: send.at } })) }];
  }
  if (feedback.refuseSave !== null) return [400, feedback.refuseSave];
  const reply = body as Record<string, unknown>;
  const target = targetOf(reply);
  const there = draft.find((k) => k.target === target);
  if (there !== undefined) {
    there.reply = reply;
    return [200, { reply: there }];
  }
  const one: Kept = { id: feedback.next++, target, reply, updatedAt: "2026-12-12T12:00:00Z" };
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
    ["POST", { page: 1, id: "flow-2-n2", said: "どちらでもない", what: "どれが箱の名前ですか" }],
    "DELETE api/documents/7/feedback/1",
  ]);
});

it("sends the draft and shows the line to paste, with a button that copies it", async () => {
  feedback.kept.push({ id: 1, target: "p3 doubt charts", reply: { page: 3, id: "charts", answer: "accept" }, updatedAt: "2026-12-12T12:00:00Z" });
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
  feedback.kept.push({ id: 1, target: "p3 doubt charts", reply: { page: 3, id: "charts", answer: "accept" }, updatedAt: "2026-12-12T12:00:00Z" });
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

/** The part of drawn box index that a drag takes hold of: its handle on a side or corner, or its body. */
function grip(index: number, which: string) {
  const element = window.document.querySelector(`[data-box="${String(index)}"] [data-grip="${which}"]`);
  if (element === null) throw new Error(`box ${String(index)} has no ${which}`);
  return element;
}

/** Opens page 1 with the draft holding boxes, and said of the whole page, loads its picture, and waits until the draft can be changed. */
async function openWith(boxes: object[] = [], said = "") {
  if (boxes.length > 0 || said !== "") {
    feedback.kept.push({ id: 1, target: "p1 words", reply: { page: 1, said, boxes }, updatedAt: "2026-12-12T12:00:00Z" });
    feedback.next = 2;
  }
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  loadPicture(200, 100);
  await screen.findByText(/^Write about the whole page|^Write what to improve|^This page holds/);
  stage();
}

/** The button that takes out the selected box. */
const takeOutButton = () => screen.queryByRole("button", { name: /^Take out box / });

/** The field in the bar: the selected box's comment, or the words on the whole page. */
const field = () => within(screen.getByRole("region", { name: "Page" })).getByRole<HTMLTextAreaElement>("textbox");

/** Waits until the change on its way is in the draft, and the page shows it. */
async function settled() {
  await waitFor(() => {
    expect(feedback.asked.length).toBeGreaterThan(0);
    expect(field().disabled).toBe(false);
  });
  await act(() => new Promise((resolve) => setTimeout(resolve, 0)));
}

const area2Note = { at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
const drawnAt = (left: number, top: number, extra: object = {}) => ({ at: [left, top, 0.2, 0.2], said: "", ...extra });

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

  await screen.findByRole("button", { name: "Box A" });
  expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [{ at: [0.1, 0.1, 0.4, 0.4], said: "" }] }]]);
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

  await screen.findByRole("button", { name: "Box A" });
  expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [{ at: [0.1, 0.2, 0.895, 0.39], said: "" }] }]]);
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
  const tag = screen.getByRole("button", { name: "Box B" });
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
  expect(placeOf("Box B")).toEqual(["60%", "60%", "20%", "20%"]);
  fireEvent.pointerUp(tag, { pointerId: 1, clientX: 130, clientY: 65 });
  fireEvent.click(tag);
  expect(tag.getAttribute("aria-pressed")).toBe("true");
  expect(placeOf("Box B")).toEqual(["60%", "60%", "20%", "20%"]);
  await settled();

  drag([160, 80], [170, 90], grip(1, "se"));
  await settled();
  drag([120, 60], [500, 60], grip(1, "w"));
  await settled();
  expect(placeOf("Box B")).toEqual(["81%", "60%", "4%", "30%"]);

  expect(changes()).toEqual([
    ["POST", { page: 1, said: "", boxes: [area2Note, { ...drawnAt(0.6, 0.6) }] }],
    ["POST", { page: 1, said: "", boxes: [area2Note, { ...drawnAt(0.6, 0.6), at: [0.6, 0.6, 0.25, 0.3] }] }],
    ["POST", { page: 1, said: "", boxes: [area2Note, { ...drawnAt(0.6, 0.6), at: [0.81, 0.6, 0.04, 0.3] }] }],
  ]);
});

it("puts a moved box back where the draft has it when the app refuses the move", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  feedback.refuseSave = "the app is down";
  drag([110, 55], [130, 65], screen.getByRole("button", { name: "Box A" }));
  expect(await screen.findByText("Couldn't save it: the app is down.")).toBeDefined();
  expect(placeOf("Box A")).toEqual(["50%", "50%", "20%", "20%"]);
});

it("moves the selected box with the arrow keys, saving when the key is let go, takes it out with Delete and lets it go with Escape", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.1, 0.1)]);
  const picture = stage();
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  expect(placeOf("Box A")).toEqual(["51%", "50%", "20%", "20%"]);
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
  expect(takeOutButton()).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Box B" }));
  fireEvent.keyDown(picture, { key: "Delete" });
  await waitFor(() => {
    expect(screen.getAllByRole("button", { name: /^Box / }).map((b) => b.textContent)).toEqual(["A"]);
  });
  expect(takeOutButton()).toBeNull();

  const moved = { ...drawnAt(0.51, 0.55), at: [0.51, 0.55, 0.195, 0.2] };
  expect(changes()).toEqual([
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.51, 0.5), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.51, 0.55), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, said: "", boxes: [moved, drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, said: "", boxes: [moved] }],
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
    expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [{ at: [0.1, 0.1, 0.5, 0.5], said: "" }] }]]);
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
  expect(await screen.findByRole("button", { name: "Box A" })).toBeDefined();
  expect(screen.queryByText("Couldn't save it: the app is down.")).toBeNull();
});

it("draws no more boxes on a page that holds as many as the draft takes", async () => {
  const boxes = Array.from({ length: 52 }, (_, i) => ({ at: [(i % 10) / 10, Math.floor(i / 10) / 10, 0.05, 0.05], said: "" }));
  await openWith(boxes);
  expect(screen.getByRole("button", { name: "Box AZ" })).toBeDefined();
  expect(screen.getByRole("status").textContent).toBe("This page holds 52 boxes, the most the draft takes for a page.");
  drag([195, 95], [199, 99]);
  drag([2, 98], [60, 99]);
  expect(changes()).toEqual([]);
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
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.keyDown(screen.getByRole("button", { name: "Box B" }), { key: "Delete" });
  fireEvent.keyDown(screen.getByRole("button", { name: /^Area 1,/ }), { key: "Backspace" });
  expect(changes()).toEqual([]);
  fireEvent.keyDown(screen.getByRole("button", { name: "Box A" }), { key: "Delete" });
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [drawnAt(0.1, 0.1)] }]]);
  });
});

it("changes nothing on the page while another change is on its way", async () => {
  await openWith([drawnAt(0.5, 0.5, { said: "表" }), drawnAt(0.1, 0.1)]);
  drag([110, 55], [130, 65], screen.getByRole("button", { name: "Box A: 表" }));
  expect(window.document.querySelector("[data-grip='se']")).toBeNull();
  expect(takeOutButton()?.hasAttribute("disabled")).toBe(true);
  fireEvent.keyDown(stage(), { key: "Delete" });
  const other = screen.getByRole("button", { name: "Box B" });
  fireEvent.pointerDown(other, { button: 0, pointerId: 1, clientX: 30, clientY: 15 });
  fireEvent.pointerMove(other, { pointerId: 1, clientX: 60, clientY: 30 });
  expect(placeOf("Box B")).toEqual(["10%", "10%", "20%", "20%"]);
  fireEvent.pointerUp(other, { pointerId: 1, clientX: 60, clientY: 30 });
  await settled();
  expect(window.document.querySelectorAll("[data-grip='se']")).toHaveLength(1);
  expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [drawnAt(0.6, 0.6, { said: "表" }), drawnAt(0.1, 0.1)] }]]);
});

it("saves a box moved by the keys when the focus leaves the picture before the key is let go, and ignores Cmd or Ctrl with an arrow", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  const picture = stage();
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.keyDown(picture, { key: "ArrowRight", metaKey: true });
  fireEvent.keyDown(picture, { key: "ArrowRight", ctrlKey: true });
  expect(placeOf("Box A")).toEqual(["50%", "50%", "20%", "20%"]);
  fireEvent.keyDown(picture, { key: "ArrowRight" });
  fireEvent.blur(picture);
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [drawnAt(0.505, 0.5)] }]]);
  });
});

it("selects no area with the click that ends a box drawn over it", async () => {
  await openWith();
  const area = screen.getByRole("button", { name: /^Area 2, flow/ });
  drag([30, 45], [70, 80], area);
  fireEvent.click(area);
  expect(area.getAttribute("aria-pressed")).toBe("false");
  expect(await screen.findByRole("button", { name: "Box A" })).toBeDefined();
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
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.keyDown(picture, { key: "Escape" });
  window.document.removeEventListener("keydown", listen);
  expect(escapes).toHaveBeenCalledTimes(1);
  expect(takeOutButton()).toBeNull();

  const tag = screen.getByRole("button", { name: "Box A" });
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
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.6, 0.6), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.6, 0.595), drawnAt(0.1, 0.1)] }],
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.1, 0.1)] }],
  ]);
});

it("keeps the box selected when Escape is pressed on an area's tag", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.keyDown(screen.getByRole("button", { name: /^Area 1,/ }), { key: "Escape" });
  expect(takeOutButton()?.textContent).toBe("Take out box A");
});

it("selects a box as it is drawn, so its comment can be written at once, and keeps it with Enter", async () => {
  await openWith();
  drag([20, 10], [120, 60]);
  const comment = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Comment on box A" });
  expect(window.document.activeElement).toBe(comment);
  expect(screen.queryByRole("textbox", { name: "What to improve on the page" })).toBeNull();
  expect(screen.getByText(/^Write what to improve: on the box selected/)).toBeDefined();
  fireEvent.change(comment, { target: { value: " 線の文字を\n分ける " } });
  fireEvent.keyDown(comment, { key: "Enter", shiftKey: true });
  fireEvent.keyDown(comment, { key: "Enter", isComposing: true });
  expect(changes()).toHaveLength(1);
  fireEvent.keyDown(comment, { key: "Enter" });
  expect(await screen.findByRole("button", { name: /^Box A: 線の文字を/ })).toBeDefined();
  expect(screen.getByText(/^Drag the box to move it/)).toBeDefined();
  const at = [0.1, 0.1, 0.5, 0.5];
  expect(changes()).toEqual([
    ["POST", { page: 1, said: "", boxes: [{ at, said: "" }] }],
    ["POST", { page: 1, said: "", boxes: [{ at, said: "線の文字を\n分ける" }] }],
  ]);
});

it("writes on the whole page while no box is selected, keeping the boxes, and takes the words out when emptied", async () => {
  await openWith([drawnAt(0.5, 0.5, { said: "表" })]);
  const write = async (text: string) => {
    fireEvent.change(field(), { target: { value: text } });
    fireEvent.keyDown(field(), { key: "Enter" });
    await settled();
  };
  expect(field().getAttribute("aria-label")).toBe("What to improve on the page");
  await write("番号つきの手順にする");
  await write("");
  expect(field().value).toBe("");
  expect(changes()).toEqual([
    ["POST", { page: 1, said: "番号つきの手順にする", boxes: [drawnAt(0.5, 0.5, { said: "表" })] }],
    ["POST", { page: 1, said: "", boxes: [drawnAt(0.5, 0.5, { said: "表" })] }],
  ]);
});

it("takes the reply out of the draft with the last of the page's words and boxes", async () => {
  await openWith([drawnAt(0.5, 0.5, { said: "表" })]);
  fireEvent.click(screen.getByRole("button", { name: "Box A: 表" }));
  fireEvent.click(screen.getByRole("button", { name: "Take out box A" }));
  await waitFor(() => {
    expect(changes()).toEqual(["DELETE api/documents/7/feedback/1"]);
  });
  expect(await screen.findByRole("button", { name: "Send feedback (0)" })).toBeDefined();
});

it("keeps what is being written of the page and of each box while another is selected, a save is refused and a box is moved", async () => {
  await openWith([drawnAt(0.5, 0.5), drawnAt(0.1, 0.1)]);
  fireEvent.change(field(), { target: { value: "ページ" } });
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  expect(field().value).toBe("");
  feedback.refuseSave = "the app is down";
  fireEvent.change(field(), { target: { value: "書きかけ" } });
  fireEvent.blur(field());
  expect(await screen.findByText("Couldn't save it: the app is down.")).toBeDefined();
  expect(field().value).toBe("書きかけ");
  feedback.refuseSave = null;
  await settled();
  fireEvent.keyDown(stage(), { key: "ArrowRight" });
  fireEvent.keyUp(stage(), { key: "ArrowRight" });
  await waitFor(() => {
    expect(placeOf("Box A")).toEqual(["50.5%", "50%", "20%", "20%"]);
    expect(field().disabled).toBe(false);
  });
  expect(field().value).toBe("書きかけ");
  fireEvent.click(screen.getByRole("button", { name: "Box B" }));
  expect(field().value).toBe("");
  fireEvent.keyDown(stage(), { key: "Escape" });
  expect(field().value).toBe("ページ");
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  expect(field().value).toBe("書きかけ");
});

it("keeps a box's comment on leaving its field, and lets go of the box with Escape there", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.change(field(), { target: { value: "見出し" } });
  fireEvent.keyDown(field(), { key: "Escape" });
  expect(takeOutButton()).toBeNull();
  expect(await screen.findByRole("button", { name: "Box A: 見出し" })).toBeDefined();
  expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [drawnAt(0.5, 0.5, { said: "見出し" })] }]]);
});

it("leaves the field for the page to the person who went to it while a box was being saved", async () => {
  await openWith();
  drag([20, 10], [120, 60]);
  fireEvent.focus(field());
  await screen.findByRole("button", { name: "Box A" });
  expect(takeOutButton()).toBeNull();
  expect(field().getAttribute("aria-label")).toBe("What to improve on the page");
});

it("says so when a drag comes while a change is being saved, until a box is drawn", async () => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.change(field(), { target: { value: "見出し" } });
  const picture = stage();
  fireEvent.pointerDown(picture, { button: 0, pointerId: 1, clientX: 20, clientY: 10 });
  fireEvent.pointerMove(picture, { pointerId: 1, clientX: 60, clientY: 40 });
  fireEvent.blur(field());
  fireEvent.pointerUp(picture, { pointerId: 1, clientX: 60, clientY: 40 });
  expect(await screen.findByText(/^That change wasn't made/)).toBeDefined();
  await settled();
  drag([20, 10], [60, 40]);
  expect(await screen.findByRole("button", { name: "Box B" })).toBeDefined();
  expect(screen.queryByText(/^That change wasn't made/)).toBeNull();
});

it("moves no other box when the one being dragged is taken out before it is dropped", async () => {
  await openWith([drawnAt(0.1, 0.4), drawnAt(0.5, 0.5)]);
  const target = grip(0, "move");
  fireEvent.click(screen.getByRole("button", { name: "Box A" }));
  fireEvent.pointerDown(target, { button: 0, pointerId: 1, clientX: 30, clientY: 50 });
  fireEvent.pointerMove(target, { pointerId: 1, clientX: 60, clientY: 50 });
  fireEvent.click(screen.getByRole("button", { name: "Take out box A" }));
  await waitFor(() => {
    expect(screen.getAllByRole("button", { name: /^Box / })).toHaveLength(1);
  });
  await settled();
  fireEvent.pointerUp(stage(), { pointerId: 1, clientX: 60, clientY: 50 });
  await new Promise((resolve) => setTimeout(resolve, 20));
  expect(changes()).toEqual([["POST", { page: 1, said: "", boxes: [drawnAt(0.5, 0.5)] }]]);
});

it("lists a page's words and its boxes' comments in the draft as one reply, and takes it out whole", async () => {
  await openWith([drawnAt(0.5, 0.5, { said: "見出し" }), drawnAt(0.1, 0.1)], "表にする");
  fireEvent.click(screen.getByRole("tab", { name: /^Notes/ }));
  const item = within(screen.getByRole("list", { name: "The draft" })).getByRole("listitem");
  expect(item.textContent).toContain("表にする\nA: 見出し");
  fireEvent.click(within(item).getByRole("button", { name: "Take out p1 · boxes A, B" }));
  expect(await screen.findByText(/^Nothing is in the draft yet/)).toBeDefined();
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  // The field keeps the words it was following, to add again.
  expect(field().value).toBe("表にする");
});

it("leaves nothing on the page after a send but what was being written", async () => {
  await openWith([drawnAt(0.5, 0.5)], "表にする");
  fireEvent.click(screen.getByRole("button", { name: "Send feedback (1)" }));
  await screen.findByRole("button", { name: "Send feedback (0)" });
  expect(screen.queryByRole("button", { name: /^Box / })).toBeNull();
  expect(field().value).toBe("");
  fireEvent.change(field(), { target: { value: "二度目" } });
  fireEvent.keyDown(field(), { key: "Enter" });
  await settled();
  fireEvent.change(field(), { target: { value: "三度目" } });
  fireEvent.click(await screen.findByRole("button", { name: "Send feedback (1)" }));
  await screen.findByRole("button", { name: "Send feedback (0)" });
  expect(field().value).toBe("三度目");
});

// Leaving the field for the send button saves the comment, and the press lands before the app has answered.
it.each([
  ["sends a box's comment typed just before the send button is pressed", null, "Send feedback (0)"],
  ["sends nothing when that comment could not be saved", "the disk is full", "Send feedback (1)"],
])("%s", async (_, refuseSave, after) => {
  await openWith([drawnAt(0.5, 0.5)]);
  fireEvent.click(screen.getByRole("button", { name: /^Box A/ }));
  const comment = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Comment on box A" });
  fireEvent.change(comment, { target: { value: "画像にして" } });
  feedback.refuseSave = refuseSave;
  fireEvent.blur(comment);
  fireEvent.click(screen.getByRole("button", { name: "Send feedback (1)" }));
  await waitFor(() => {
    expect(screen.getByRole("button", { name: after }).hasAttribute("disabled")).toBe(refuseSave === null);
  });
  const save = ["POST", { page: 1, said: "", boxes: [drawnAt(0.5, 0.5, { said: "画像にして" })] }];
  expect(changes()).toEqual(refuseSave === null ? [save, "POST api/documents/7/feedback/send"] : [save]);
});

it("sends the words on the whole page typed just before the send button is pressed", async () => {
  await openWith([drawnAt(0.5, 0.5, { said: "表にする" })]);
  fireEvent.change(field(), { target: { value: "順に書く" } });
  fireEvent.blur(field());
  fireEvent.click(screen.getByRole("button", { name: "Send feedback (1)" }));
  await screen.findByRole("button", { name: "Send feedback (0)" });
  expect(changes()).toEqual([
    ["POST", { page: 1, said: "順に書く", boxes: [drawnAt(0.5, 0.5, { said: "表にする" })] }],
    "POST api/documents/7/feedback/send",
  ]);
});

it("offers the words but no box on a page without a picture", async () => {
  const [status, page] = page1;
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), picture: false }];
  open("/TOKEN/documents/7?page=1");
  expect(await screen.findByText("Write what to improve. This page has no picture to draw a box on.")).toBeDefined();
  fireEvent.change(field(), { target: { value: "表にする" } });
  fireEvent.keyDown(field(), { key: "Enter" });
  await waitFor(() => {
    expect(changes()).toEqual([["POST", { page: 1, said: "表にする", boxes: [] }]]);
  });
});

it("does nothing with a selected area but mark its lines", async () => {
  await openWith();
  fireEvent.click(screen.getByRole("button", { name: /^Area 2,/ }));
  expect(field().getAttribute("aria-label")).toBe("What to improve on the page");
  expect(takeOutButton()).toBeNull();
  expect(screen.queryByRole("combobox")).toBeNull();
});

it.each([
  [null, null, null],
  [{ missing: [], current: false }, null, null],
  [{ missing: [{ text: "承認する", now: 0, built: 1 }], current: true }, "1 text of the file is missing from page.md.", ["承認する"]],
  [
    { missing: [{ text: "承認する", now: 0, built: 1 }, { text: "はい", now: 1, built: 2 }], current: false },
    "2 texts of the file are missing from page.md. page.md has changed since it was checked.",
    ["承認する", "はい (1 of 2)"],
  ],
])("says which of the file's texts page.md lacks, given %j", async (textCheck, summary, texts) => {
  const [status, page] = page1;
  answers["api/documents/7/pages/1"] = [status, { ...Object(page), textCheck }];
  open("/TOKEN/documents/7?page=1");
  await screen.findByRole("img", { name: "The page" });
  const list = screen.queryByRole("list", { name: "Missing texts", hidden: true });
  expect(list?.closest("details")?.querySelector("summary")?.textContent ?? null).toBe(summary);
  expect(list === null ? null : [...list.children].map((item) => item.textContent)).toEqual(texts);
});
