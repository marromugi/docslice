// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterAll, afterEach, beforeAll, beforeEach, expect, it, vi } from "vitest";
import { App } from "@/App";

const spot = { page: 1, x: 0.1, y: 0.2, w: 0.5, h: 0.25 };
const document7 = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "帳票 A", kept: true, reviewed: true, createdAt: "2026-12-11T08:00:00Z" };
const proposal = { n: 1, what: "題名を見出しにする", why: "題名なので", note: "", example: "## 受付の題名", options: [], own: false, answer: null, result: "", said: "" };
const at = (page: number) => ({ document: 7, page, words: ["**受付**"] });
const choice = { ...proposal, n: 2, what: "表の形を揃える", example: "", options: [{ name: "Markdown", note: "", example: "| 甲 |\n|---|" }, { name: "HTML", note: "「項目」が 2 回減る", example: "<table><tr><td>乙</td></tr></table>" }], places: [at(1)] };

/** The page's document, as the app reads it. */
let body: string;

/** The tidying the app holds; each test has one of its own ID, for answers not sent are kept by it. */
let tidy: { id: number; state: string; proposals: unknown[]; [key: string]: unknown };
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
      tidy = { ...tidy, state: "looking", proposals: [], noticed: [] };
      return Response.json({ tidy });
    }
    tidy = { ...tidy, state: url.endsWith("/drop") ? "dropped" : "making" };
    return Response.json({ tidy });
  }
  if (url === "api/tidies") return Response.json({ tidies: [tidy] });
  if (/^api\/tidies\/\d+\/handoff$/.test(url)) return Response.json({ ...pane, left: true, command: `/docslice:tidy --id ${String(tidy.id)}` });
  if (url.startsWith("api/tidies/")) return Response.json({ tidy });
  if (url === "api/documents") return Response.json({ documents: [document7, { ...document7, id: 8, name: "new.xlsx", reviewed: false }] });
  if (url.includes("/pages/")) return Response.json({ view: { written: true, mark: "a", body, notes: [{ line: 5, text: "原本を持参" }], spots: [[], [], [spot]], places: {}, comments: [], questions: [] } });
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
  tidy = { id: last, folder: "帳票 A", wish: "表だけ", state: "proposed", startedAt: "2026-12-24T03:00:00Z", documents: [document7], proposals: [{ ...proposal, places: [at(1), at(2)] }, choice], noticed: [{ ...at(2), said: "番号が合わない" }] };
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
const cardOf = (n: number) => screen.findByRole("listitem", { name: `Proposal ${String(n)}` });
const press = (within_: HTMLElement, name: string) => {
  fireEvent.click(within(within_).getByRole("button", { name }));
};
const sendButton = () => screen.getByRole<HTMLButtonElement>("button", { name: "Send" });

it("shows a proposal beside its page, and where on it the words lie", async () => {
  open(`tidy/${String(tidy.id)}`);
  expect(within(await cardOf(1)).getByText("題名なので")).toBeDefined();
  expect(await screen.findByRole("heading", { name: "窓口", level: 1 })).toBeDefined();
  await waitFor(() => {
    expect(document.querySelector<HTMLElement>("[data-spot]")?.style.left).toBe("10%");
  });
  expect(screen.getByRole("link", { name: "Open document" }).getAttribute("href")).toBe("/TOKEN/documents/7?page=1");
  expect(screen.getByRole("link", { name: "帳票 A" }).getAttribute("href")).toContain("/TOKEN/folder?name=");
  press(await cardOf(1), "p. 2");
  expect(screen.getByRole("link", { name: "Open document" }).getAttribute("href")).toBe("/TOKEN/documents/7?page=2");
});

it("shows a few lines as they would be, of the option chosen", async () => {
  open(`tidy/${String(tidy.id)}`);
  await cardOf(1);
  fireEvent.click(screen.getByRole("tab", { name: "If made" }));
  expect(screen.getByRole("heading", { name: "受付の題名", level: 2 })).toBeDefined();
  fireEvent.click(within(await cardOf(2)).getByRole("radio", { name: "HTML" }));
  expect(screen.getByRole("cell", { name: "乙" })).toBeDefined();
  expect(within(await cardOf(2)).getByText("「項目」が 2 回減る")).toBeDefined();
});

it("sends every answer once all are given, with what the person adds", async () => {
  open(`tidy/${String(tidy.id)}`);
  const first = await cardOf(1);
  fireEvent.click(within(first).getByRole("checkbox", { name: "Change p. 2 of book.xlsx too" }));
  expect(within(first).getByRole<HTMLInputElement>("checkbox", { name: "Change p. 1 of book.xlsx too" }).disabled).toBe(true);
  press(first, "Change it…");
  expect(screen.getByText("2 left to answer")).toBeDefined();
  fireEvent.change(within(first).getByRole("textbox"), { target: { value: " 小見出しに " } });
  fireEvent.click(screen.getByRole("button", { name: "Add one of your own for p. 1" }));
  fireEvent.click(screen.getByRole("button", { name: "Make the rest" }));
  expect(sendButton().disabled).toBe(true);
  fireEvent.change(screen.getByRole("textbox", { name: "What to change" }), { target: { value: "備考を上へ" } });
  fireEvent.click(within(screen.getByRole("listitem", { name: "Your own" })).getByRole("button", { name: /p\. 1/ }));
  fireEvent.click(sendButton());
  expect(await screen.findByText(`/docslice:tidy --id ${String(tidy.id)}`)).toBeDefined();
  expect(await screen.findByRole("heading", { name: "窓口" })).toBeDefined(); // no longer on the own change, which is gone
  expect(sent).toEqual([
    {
      url: `api/tidies/${String(tidy.id)}/answers`,
      body: {
        answers: [
          { n: 1, answer: "change", option: 0, except: [2], said: "小見出しに" },
          { n: 2, answer: "make", option: 1, except: [], said: "" },
        ],
        own: [{ said: "備考を上へ", places: [{ document: 7, page: 1, words: [] }] }],
      },
    },
  ]);
});

it("keeps the answers when the app refuses them, and over a look at another screen", async () => {
  refusal = "book.xlsx is no longer marked reviewed";
  const page = open(`tidy/${String(tidy.id)}`);
  press(await cardOf(1), "Skip");
  press(await cardOf(2), "Skip");
  fireEvent.click(sendButton());
  expect((await screen.findByRole("alert")).textContent).toBe("Couldn't send the answers: book.xlsx is no longer marked reviewed.");
  page.unmount();
  open(`tidy/${String(tidy.id)}`);
  await cardOf(1);
  expect(screen.getByText("All answered")).toBeDefined();
});

it("tells what became of each once it is made, and takes no more answers", async () => {
  const given = { n: 1, answer: "make", option: 0, except: [], said: "" };
  tidy = { ...tidy, state: "finished", proposals: [{ ...proposal, places: [at(1)], answer: given, result: "made" }, { ...choice, answer: { ...given, n: 2, option: 1 }, result: "undone", said: "言葉が消える" }, { ...proposal, n: 3, places: [at(1)], answer: { ...given, n: 3, answer: "skip" } }] };
  open(`tidy/${String(tidy.id)}`);
  expect(within(await cardOf(1)).getByText("Made")).toBeDefined();
  expect(within(await cardOf(2)).getByText("言葉が消える")).toBeDefined();
  expect(within(await cardOf(2)).getByText("Not made")).toBeDefined();
  expect(within(await cardOf(3)).getByText("Skipped")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Send" })).toBeNull();
  expect(within(await cardOf(1)).queryByRole("button", { name: "Make it" })).toBeNull();
});

it("gives up a tidying whose proposals never came", async () => {
  tidy = { ...tidy, state: "looking", proposals: [], noticed: [] };
  open(`tidy/${String(tidy.id)}`);
  fireEvent.click(await screen.findByRole("button", { name: "Give up" }));
  expect(sent).toEqual([]);
  fireEvent.click(screen.getByRole("button", { name: "Give it up" }));
  expect(await screen.findByText("Given up")).toBeDefined();
});

it("says on the list how many of a folder are reviewed, and leads to its proposals", async () => {
  open("");
  expect(await screen.findByText("1 of 2 reviewed")).toBeDefined();
  expect((await screen.findByRole("link", { name: "See 2 proposals" })).getAttribute("href")).toBe(`/TOKEN/tidy/${String(tidy.id)}`);
});

it("leads from the folder and from the document's row to its proposals", async () => {
  open("folder?name=帳票 A");
  expect((await screen.findByRole("link", { name: "See proposals" })).getAttribute("href")).toBe(`/TOKEN/tidy/${String(tidy.id)}`);
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  expect(await screen.findByRole("link", { name: "See 2 proposals" })).toBeDefined();
});

it("gives the line that tidies a folder, with what is asked of this time", async () => {
  tidy = { ...tidy, folder: "", state: "dropped", documents: [] };
  open("");
  fireEvent.click(await screen.findByRole("button", { name: "Tidy 1 reviewed: 帳票 A" }));
  const dialog = screen.getByRole("dialog", { name: "Tidy 帳票 A" });
  fireEvent.click(within(dialog).getByRole("button", { name: "Start" }));
  expect(await within(dialog).findByText("/docslice:tidy '帳票 A'")).toBeDefined();
  fireEvent.change(within(dialog).getByRole("textbox"), { target: { value: "表だけ" } });
  expect(within(dialog).queryByText("/docslice:tidy '帳票 A'")).toBeNull();
  fireEvent.click(within(dialog).getByRole("button", { name: "Start" }));
  expect(await within(dialog).findByText("/docslice:tidy '帳票 A' '表だけ'")).toBeDefined();
});

it("brings the place into sight once, and leaves the page alone while what it reads stays the same", async () => {
  const brought = vi.fn();
  Element.prototype.scrollIntoView = function (this: Element) {
    brought(this.textContent);
  };
  open(`tidy/${String(tidy.id)}`);
  await waitFor(() => {
    expect(brought).toHaveBeenCalledWith("受付");
  });
  await waitFor(() => {
    expect(document.querySelector("[data-spot]")).not.toBeNull();
  });
  brought.mockClear();
  tidy = { ...tidy, documents: [{ ...document7, reviewed: false }] };
  press(await cardOf(1), "Make it");
  expect(await screen.findByText(/No longer marked reviewed/, {}, { timeout: 3500 })).toBeDefined();
  expect(brought).not.toHaveBeenCalled();
});

it("sends nothing while a change is taken to a document no longer reviewed", async () => {
  tidy = { ...tidy, documents: [{ ...document7, reviewed: false }] };
  open(`tidy/${String(tidy.id)}`);
  press(await cardOf(1), "Make it");
  press(await cardOf(2), "Skip");
  expect(screen.getByText(/No longer marked reviewed.*book\.xlsx/)).toBeDefined();
  expect(sendButton().disabled).toBe(true);
  press(await cardOf(1), "Skip");
  expect(sendButton().disabled).toBe(false);
});

it("takes an own change back, and sends once however often it is pressed", async () => {
  open(`tidy/${String(tidy.id)}`);
  await cardOf(1);
  fireEvent.click(screen.getByRole("button", { name: "Add one of your own for p. 1" }));
  fireEvent.click(screen.getByRole("button", { name: "Remove" }));
  expect(screen.queryByRole("listitem", { name: "Your own" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Make the rest" }));
  fireEvent.click(sendButton());
  fireEvent.click(screen.getByRole("button", { name: "Sending…" }));
  await screen.findByText(`/docslice:tidy --id ${String(tidy.id)}`);
  expect(sent).toHaveLength(1);
});

it("asks before the window is left with answers not sent, and not after", async () => {
  const leave = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));
  open(`tidy/${String(tidy.id)}`);
  await cardOf(1);
  expect(leave()).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Make the rest" }));
  expect(leave()).toBe(true);
  fireEvent.click(sendButton());
  await screen.findByText(`/docslice:tidy --id ${String(tidy.id)}`);
  expect(leave()).toBe(false);
});

it("shows none of the answers that were not sent once it was answered elsewhere", async () => {
  const page = open(`tidy/${String(tidy.id)}`);
  press(await cardOf(1), "Make it");
  fireEvent.click(screen.getByRole("button", { name: "Add one of your own for p. 1" }));
  page.unmount();
  tidy = { ...tidy, state: "dropped" };
  open(`tidy/${String(tidy.id)}`);
  expect(within(await cardOf(1)).getByText("Not answered")).toBeDefined();
  expect(screen.queryByRole("listitem", { name: "Your own" })).toBeNull();
});

it("draws the page's footnotes, which a proposal may be about", async () => {
  open(`tidy/${String(tidy.id)}`);
  await cardOf(1);
  expect(await screen.findByText("原本を持参")).toBeDefined();
});

it("tells a document's row of its own proposals alone, and lets only a reviewed one start", async () => {
  const other = { ...at(1), document: 9 };
  tidy = { ...tidy, proposals: [{ ...proposal, places: [other] }] };
  const page = open("folder?name=帳票 A");
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  expect(await screen.findByRole("link", { name: "Nothing to tidy" })).toBeDefined();
  fireEvent.click(screen.getByRole("tab", { name: /^To review/ }));
  expect((await screen.findByRole<HTMLButtonElement>("button", { name: "Tidy: new.xlsx" })).disabled).toBe(true);
  page.unmount();
  const given = { n: 1, answer: "skip", option: 0, except: [], said: "" };
  tidy = { ...tidy, state: "finished", proposals: [{ ...proposal, places: [at(1)], answer: given }] };
  open("folder?name=帳票 A");
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  expect((await screen.findByRole<HTMLButtonElement>("button", { name: "Tidy: book.xlsx" })).disabled).toBe(false);
  expect(screen.getAllByText("Nothing changed").length).toBeGreaterThan(0);
});

it("starts a folder's tidying from its own page, after the same warning", async () => {
  pane = { state: "working", note: "", again: false };
  tidy = { ...tidy, folder: "", state: "looking" };
  open("folder?name=帳票 A");
  fireEvent.click(await screen.findByRole("button", { name: "Tidy 1 reviewed: 帳票 A" }));
  const dialog = screen.getByRole("dialog", { name: "Tidy 帳票 A" });
  expect(within(dialog).getByText("Proposals being made or waiting for your answer are dropped: book.xlsx")).toBeDefined();
  fireEvent.click(within(dialog).getByRole("button", { name: "Start" }));
  await waitFor(() => {
    expect(sent).toEqual([{ url: "api/tidies", body: { folder: "帳票 A", wish: "" } }]);
  });
});

it.each(["proposed", "looking"])("says whose proposals another tidying of the folder drops, one %s", async (state) => {
  tidy = { ...tidy, folder: "", state };
  open("");
  fireEvent.click(await screen.findByRole("button", { name: "Tidy 1 reviewed: 帳票 A" }));
  expect(screen.getByText("Proposals being made or waiting for your answer are dropped: book.xlsx")).toBeDefined();
});

const startOf = (name: string) => {
  fireEvent.click(within(screen.getByRole("dialog", { name: `Tidy ${name}` })).getByRole("button", { name: "Start" }));
};

it("starts a folder's tidying in a pane, and shows what the pane does", async () => {
  tidy = { ...tidy, state: "dropped" };
  pane = { state: "queued", note: "", again: false };
  open("");
  fireEvent.click(await screen.findByRole("button", { name: "Tidy 1 reviewed: 帳票 A" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Only for this time (optional)" }), { target: { value: " 表だけ " } });
  startOf("帳票 A");
  expect(await screen.findByText(/Waiting for a pane in herdr/)).toBeDefined();
  expect(window.location.pathname).toBe(`/TOKEN/tidy/${String(tidy.id)}`);
  expect(sent).toEqual([{ url: "api/tidies", body: { folder: "帳票 A", wish: "表だけ" } }]);
  expect(screen.queryByText(/^\/docslice:tidy/)).toBeNull();
});

it("starts one document alone, and says why when it can't", async () => {
  tidy = { ...tidy, state: "dropped" };
  refusal = "no document of it can be tidied:\nbook.xlsx: 1 comments have no answer yet";
  open("folder?name=帳票 A");
  fireEvent.click(await screen.findByRole("tab", { name: /^Reviewed/ }));
  fireEvent.click(await screen.findByRole("button", { name: "Tidy: book.xlsx" }));
  startOf("book.xlsx");
  expect((await screen.findByRole("alert")).textContent).toContain("1 comments have no answer yet");
  expect(sent).toEqual([{ url: "api/tidies", body: { document: 7, wish: "" } }]);
  expect(window.location.pathname).toBe("/TOKEN/folder");
});

it("hands a tidying whose pane was lost to herdr again", async () => {
  tidy = { ...tidy, state: "making" };
  pane = { state: "lost", note: "closed", again: true };
  open(`tidy/${String(tidy.id)}`);
  expect(await screen.findByText(/The pane in herdr was lost \(closed\)/)).toBeDefined();
  expect(screen.getByText(`/docslice:tidy --id ${String(tidy.id)}`)).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Send to herdr" }));
  expect(await screen.findByText(/Waiting for a pane in herdr|A pane in herdr is at work on it/)).toBeDefined();
  expect(screen.queryByText(/^\/docslice:tidy/)).toBeNull();
  expect(sent).toEqual([{ url: `api/tidies/${String(tidy.id)}/handoff`, body: undefined }]);
});

it("moves only the panes, and puts the person in the box they asked for", async () => {
  const how: unknown[] = [];
  Element.prototype.scrollIntoView = (options) => {
    how.push(options);
  };
  open(`tidy/${String(tidy.id)}`);
  press(await cardOf(1), "Change it…");
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "How to change 1" }));
  fireEvent.click(screen.getByRole("button", { name: "Add one of your own for p. 1" }));
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "What to change" }));
  await waitFor(() => {
    expect(how.length).toBeGreaterThan(1);
  });
  for (const options of how) expect(options).toMatchObject({ container: "nearest" });
});

it("marks the words anew when the page is written again, without moving to them", async () => {
  class Marks extends Set<Range> {
    constructor(...ranges: Range[]) {
      super(ranges);
    }
  }
  const highlights = new Map<string, Marks>();
  vi.stubGlobal("Highlight", Marks);
  vi.stubGlobal("CSS", { highlights });
  const marked = () => [...(highlights.get("said") ?? [])].map((range) => range.toString());
  const brought = vi.fn();
  open(`tidy/${String(tidy.id)}`);
  await waitFor(() => {
    expect(marked()).toEqual(["受付"]);
  });
  Element.prototype.scrollIntoView = brought;
  body = "# 窓口\n\n## **受付**\n";
  await screen.findByRole("heading", { name: "受付", level: 2 }, { timeout: 3500 });
  await waitFor(() => {
    expect(marked()).toEqual(["受付"]);
  });
  expect(brought).not.toHaveBeenCalled();
});

it("counts only what was taken as being made, and forgets the answers once sent", async () => {
  const page = open(`tidy/${String(tidy.id)}`);
  press(await cardOf(1), "Skip");
  fireEvent.click(screen.getByRole("button", { name: "Make the rest" }));
  fireEvent.click(sendButton());
  await screen.findByText(`/docslice:tidy --id ${String(tidy.id)}`);
  page.unmount();
  const again = open(`tidy/${String(tidy.id)}`);
  tidy = { ...tidy, state: "proposed" };
  expect(await screen.findByText("2 left to answer", {}, { timeout: 3500 })).toBeDefined();
  again.unmount();
  const answered = (n: number, said: string) => ({ n, answer: said, option: 1, except: [], said: "" });
  tidy = { ...tidy, state: "making", proposals: [{ ...proposal, places: [at(1)], answer: answered(1, "skip") }, { ...choice, answer: answered(2, "make") }] };
  open("");
  expect(await screen.findByText("Making 1 change")).toBeDefined();
});

it("says so when it can't be told whether a pane has it", async () => {
  tidy = { ...tidy, state: "making" };
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) => Promise.resolve(url.endsWith("/handoff") ? new Response("herdr could not be asked", { status: 502 }) : answer(url, init)));
  open(`tidy/${String(tidy.id)}`);
  expect((await screen.findByRole("alert")).textContent).toContain("can't be told now");
});
