// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterAll, afterEach, beforeAll, beforeEach, expect, it, vi } from "vitest";
import { App } from "@/App";

const spot = { page: 1, x: 0.1, y: 0.2, w: 0.5, h: 0.25 };
const document7 = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "帳票 A", kept: true, reviewed: true, createdAt: "2026-12-11T08:00:00Z" };
const page1 = { n: 1, document: 7, page: 1, what: "題名を見出しにした", look: [{ words: ["**受付**"], said: "太字のまま残した" }], compared: ["前に無かった言葉: 窓口"], answer: null, result: "", said: "" };
const page2 = { ...page1, n: 2, page: 2, what: "空の列を無くした", look: [], compared: [] };

/** The page's document, as the app reads it. */
let body: string;

/** The tidying the app holds; each test has one of its own ID, for answers not sent are kept by it. */
let tidy: { id: number; state: string; pages: unknown[]; [key: string]: unknown };
let sent: { url: string; body: unknown }[];
let refusal: string | null;
/** Where the tidying stands with herdr; "away" takes no work. */
let pane: { state: string; note: string; again: boolean };
let last = 0;

function answer(url: string, init?: RequestInit): Response {
  if (init?.method === "POST") {
    sent.push({ url, body: typeof init.body === "string" ? JSON.parse(init.body) : undefined });
    if (refusal !== null) return new Response(refusal, { status: 409 });
    if (url.endsWith("/handoff")) {
      pane = { state: "working", note: "", again: false };
      return Response.json({ queued: true });
    }
    if (url === "api/tidies") {
      if (pane.state === "away") return Response.json({ tidy: null, command: `/docslice:tidy '帳票 A'${typeof init.body === "string" && init.body.includes("表だけ") ? " '表だけ'" : ""}` });
      tidy = { ...tidy, state: "writing", pages: [], noticed: [] };
      return Response.json({ tidy });
    }
    tidy = { ...tidy, state: url.endsWith("/drop") ? "dropped" : "redoing" };
    return Response.json({ tidy });
  }
  if (url === "api/tidies") return Response.json({ tidies: [tidy] });
  if (/^api\/tidies\/\d+\/handoff$/.test(url)) return Response.json({ ...pane, left: true, command: `/docslice:tidy --id ${String(tidy.id)}` });
  if (url.startsWith("api/tidies/")) return Response.json({ tidy });
  if (url === "api/documents") return Response.json({ documents: [document7, { ...document7, id: 8, name: "new.xlsx", reviewed: false }] });
  const view = { written: true, mark: "a", body, notes: [{ line: 5, text: "原本を持参" }], spots: [[], [], [spot]], places: {}, comments: [], questions: [] };
  if (url.includes("/before/")) return Response.json({ view: { ...view, body: "| 受付の表 |\n|---|\n", notes: [], spots: [] } });
  if (url.includes("/pages/")) return Response.json({ view });
  const progress = { state: "written", pages: 1, written: 1, drafts: 0, waiting: 0, questions: 0, handed: false };
  if (url.endsWith("/progress")) return Response.json(progress);
  return Response.json({ document: document7, progress, pages: [1, 2].map((n) => ({ n, name: "受付", title: "", hidden: false, left: false, ratio: 1.5, written: true, drafts: 0, questions: 0 })) });
}

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    this.open = false;
  };
});
afterAll(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
});
beforeEach(() => {
  last += 1;
  tidy = { id: last, folder: "帳票 A", wish: "表だけ", model: "haiku", state: "review", startedAt: "2026-12-24T03:00:00Z", documents: [document7], pages: [page1, page2], noticed: [{ document: 7, page: 2, words: ["**受付**"], said: "番号が合わない" }] };
  sent = [];
  refusal = null;
  pane = { state: "away", note: "", again: false };
  body = "# 窓口\n\n**受付**\n";
  Element.prototype.scrollIntoView = vi.fn();
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => Promise.resolve().then(() => answer(url, init)));
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

function open(path: string) {
  window.history.replaceState(null, "", `/TOKEN/${path}`);
  return render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}
const cardOf = (n: number) => screen.findByRole("listitem", { name: `book.xlsx p. ${String(n)}` });
const press = (within_: HTMLElement, name: string) => {
  fireEvent.click(within(within_).getByRole("button", { name }));
};
const sendButton = () => screen.getByRole<HTMLButtonElement>("button", { name: "Send" });
const own = () => `tidy/${String(tidy.id)}`;

it("shows a changed page beside its source, or beside what it was before, and marks where to look", async () => {
  open(own());
  const card = await cardOf(1);
  expect(within(card).getByText("題名を見出しにした")).toBeDefined();
  expect(within(card).getByText("前に無かった言葉: 窓口")).toBeDefined();
  expect(await screen.findByRole("heading", { name: "窓口", level: 1 })).toBeDefined();
  expect(await screen.findByText("原本を持参")).toBeDefined();
  expect(document.querySelector("[data-spot]")).toBeNull();
  press(card, "太字のまま残した");
  await waitFor(() => {
    expect(document.querySelector<HTMLElement>("[data-spot]")?.style.left).toBe("10%");
  });
  fireEvent.click(screen.getByRole("tab", { name: "Before" }));
  expect(await screen.findByText("受付の表")).toBeDefined();
  expect(screen.getByRole("heading", { name: "窓口", level: 1 })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: /番号が合わない/ }));
  expect(screen.getByRole("link", { name: "Open document" }).getAttribute("href")).toBe("/TOKEN/documents/7?page=2");
});

it("sends the review once every page has an answer, and forgets it then", async () => {
  const page = open(own());
  press(await cardOf(1), "Change…");
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "How to change book.xlsx p. 1" }));
  fireEvent.click(screen.getByRole("button", { name: "Keep the rest" }));
  expect(screen.getByText("1 left to review")).toBeDefined();
  expect(sendButton().disabled).toBe(true);
  fireEvent.change(screen.getByRole("textbox"), { target: { value: " 小見出しに " } });
  fireEvent.click(sendButton());
  fireEvent.click(screen.getByRole("button", { name: "Sending…" }));
  expect(await screen.findByText(`/docslice:tidy --id ${String(tidy.id)}`)).toBeDefined();
  expect(sent).toEqual([
    {
      url: `api/tidies/${String(tidy.id)}/answers`,
      body: {
        answers: [
          { n: 1, answer: "change", said: "小見出しに" },
          { n: 2, answer: "keep", said: "" },
        ],
      },
    },
  ]);
  page.unmount();
  tidy = { ...tidy, state: "review" };
  open(own());
  expect(await screen.findByText("2 left to review")).toBeDefined();
});

it("keeps the answers when the app refuses them, and over a look at another screen", async () => {
  const leave = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));
  const page = open(own());
  await cardOf(1);
  expect(leave()).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Keep the rest" }));
  refusal = "it is dropped already";
  fireEvent.click(sendButton());
  expect((await screen.findByRole("alert")).textContent).toContain("it is dropped already");
  expect(leave()).toBe(true);
  page.unmount();
  open(own());
  expect(await screen.findByText("All reviewed")).toBeDefined();
});

it("sends nothing while a page to put back is of a document no longer reviewed", async () => {
  tidy = { ...tidy, documents: [{ ...document7, reviewed: false }] };
  open(own());
  press(await cardOf(1), "Put back");
  press(await cardOf(2), "Keep");
  expect(screen.getByText(/No longer marked reviewed.*book\.xlsx/)).toBeDefined();
  expect(sendButton().disabled).toBe(true);
  press(await cardOf(1), "Keep");
  expect(sendButton().disabled).toBe(false);
});

it("tells what became of each page, and takes no more answers", async () => {
  tidy = { ...tidy, state: "finished", pages: [{ ...page1, answer: { n: 1, answer: "change", said: "小見出しに" }, result: "undone", said: "言葉が落ちた" }, { ...page2, answer: { n: 2, answer: "back", said: "" } }] };
  open(own());
  expect(within(await cardOf(1)).getByText("言葉が落ちた")).toBeDefined();
  expect(within(await cardOf(1)).getByText("Not changed")).toBeDefined();
  expect(within(await cardOf(2)).getByText("Put back")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Send" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Keep" })).toBeNull();
});

it("gives up a tidying whose clean copy never came", async () => {
  tidy = { ...tidy, state: "writing", pages: [], noticed: [] };
  open(own());
  fireEvent.click(await screen.findByRole("button", { name: "Give up" }));
  expect(sent).toEqual([]);
  fireEvent.click(screen.getByRole("button", { name: "Give it up" }));
  expect(await screen.findByText("Given up")).toBeDefined();
});

it("leads from the list, the folder and the document's row to the pages to review", async () => {
  const list = open("");
  expect(await screen.findByText("1 of 2 reviewed")).toBeDefined();
  expect((await screen.findByRole("link", { name: "Review 2 pages" })).getAttribute("href")).toBe(`/TOKEN/${own()}`);
  list.unmount();
  open("folder?name=帳票 A");
  expect((await screen.findByRole("link", { name: "Review" })).getAttribute("href")).toBe(`/TOKEN/${own()}`);
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  expect((await screen.findAllByRole("link", { name: "Review 2 pages" })).length).toBeGreaterThan(0);
});

const dialogOf = async (name: string) => {
  fireEvent.click(await screen.findByRole("button", { name: "Tidy 1 reviewed: 帳票 A" }));
  return within(screen.getByRole("dialog", { name: `Tidy ${name}` }));
};

it("gives the line that tidies a folder, with what is asked of this time", async () => {
  tidy = { ...tidy, folder: "", state: "dropped", documents: [] };
  open("");
  const dialog = await dialogOf("帳票 A");
  fireEvent.click(dialog.getByRole("button", { name: "Start" }));
  expect(await dialog.findByText("/docslice:tidy '帳票 A'")).toBeDefined();
  fireEvent.change(dialog.getByRole("textbox"), { target: { value: "表だけ" } });
  expect(dialog.queryByText("/docslice:tidy '帳票 A'")).toBeNull();
  fireEvent.click(dialog.getByRole("button", { name: "Start" }));
  expect(await dialog.findByText("/docslice:tidy '帳票 A' '表だけ'")).toBeDefined();
});

it.each(["review", "writing"])("starts a folder's tidying by the model chosen, warning of the one it drops, in %s", async (state) => {
  pane = { state: "queued", note: "", again: false };
  tidy = { ...tidy, folder: "", state };
  open("folder?name=帳票 A");
  const dialog = await dialogOf("帳票 A");
  expect(dialog.getByText(/not reviewed yet is dropped, and its pages go back first: book\.xlsx/)).toBeDefined();
  fireEvent.change(dialog.getByRole("combobox", { name: "Written by" }), { target: { value: "sonnet" } });
  fireEvent.click(dialog.getByRole("button", { name: "Start" }));
  expect(await screen.findByText(/Waiting for a pane in herdr/)).toBeDefined();
  expect(window.location.pathname).toBe(`/TOKEN/${own()}`);
  expect(sent).toEqual([{ url: "api/tidies", body: { folder: "帳票 A", wish: "", model: "sonnet" } }]);
});

it("starts one document alone with Haiku, and says why when it can't", async () => {
  tidy = { ...tidy, state: "dropped" };
  refusal = "no document of it can be tidied:\nbook.xlsx: 1 comments have no answer yet";
  open("folder?name=帳票 A");
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  fireEvent.click(await screen.findByRole("button", { name: "Tidy: book.xlsx" }));
  fireEvent.click(within(screen.getByRole("dialog", { name: "Tidy book.xlsx" })).getByRole("button", { name: "Start" }));
  expect((await screen.findByRole("alert")).textContent).toContain("1 comments have no answer yet");
  expect(sent).toEqual([{ url: "api/tidies", body: { document: 7, wish: "", model: "haiku" } }]);
});

it("hands a tidying whose pane was lost to herdr again", async () => {
  tidy = { ...tidy, state: "redoing" };
  pane = { state: "lost", note: "closed", again: true };
  open(own());
  expect(await screen.findByText(/The pane in herdr was lost \(closed\)/)).toBeDefined();
  expect(screen.getByText(`/docslice:tidy --id ${String(tidy.id)}`)).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Send to herdr" }));
  expect(await screen.findByText(/Waiting for a pane in herdr|A pane in herdr is at work on it/)).toBeDefined();
  expect(sent).toEqual([{ url: `api/tidies/${String(tidy.id)}/handoff`, body: undefined }]);
});

it("says so when it can't be told whether a pane has it", async () => {
  tidy = { ...tidy, state: "redoing" };
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => Promise.resolve(url.endsWith("/handoff") ? new Response("herdr could not be asked", { status: 502 }) : answer(url, init)));
  open(own());
  expect((await screen.findByRole("alert")).textContent).toContain("can't be told now");
});
