// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { StrictMode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import type { Comment, Question } from "@/lib/documents/readView";
import { DocumentScreen } from "./DocumentScreen";

const spot = { page: 1, x: 0.1, y: 0.2, w: 0.5, h: 0.25 };
const body = "# 受付\n\n申込書を出す<sup>[1]</sup>\n\n<table><tr><td>窓口</td></tr></table>\n";

/** What the app holds, as its own server answers it. */
let held: { mark: string; body: string; comments: Comment[]; questions: Question[]; written: boolean; hidden: boolean; left: boolean; reviewed: boolean; handed: boolean; queued: boolean };
let sent: { url: string; body: unknown }[];

function view() {
  if (!held.written) return { written: false, mark: "", body: "", notes: [], spots: [], places: {}, comments: held.comments, questions: held.questions };
  return { written: true, mark: held.mark, body: held.body, notes: [{ line: 7, text: "原本" }], spots: [[], [], [spot], [], [], [], []], places: { p1s1: spot }, comments: held.comments, questions: held.questions };
}

function answer(url: string, init: RequestInit): Response {
  if (url === "api/documents/7/handoff") return Response.json({ state: "working", note: "", left: true, again: false });
  const drafts = held.comments.filter((c) => !c.sent).length;
  const progress = { state: held.written ? "written" : "none", pages: 1, written: held.written ? 1 : 0, drafts, waiting: 0, questions: held.questions.length, handed: held.handed };
  const document = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "", kept: true, reviewed: held.reviewed, createdAt: "2026-12-11T08:00:00Z" };
  if (url === "api/documents/7/pages/1/text") {
    if (init.method === undefined) return Response.json({ mark: held.mark, text: `${held.body}\n[^1]: 原本\n` });
    const { mark, text } = JSON.parse(init.body as string) as { mark: string; text: string };
    if (mark !== held.mark) return new Response("the document was rewritten meanwhile", { status: 409 });
    held = { ...held, mark: `${mark}+`, body: text.replace(/\n\[\^1\].*\n$/, "") };
    return Response.json({ view: view(), stale: false });
  }
  if (init.method === undefined) {
    if (url === "api/documents/7/pages/1") return Response.json({ view: view() });
    return Response.json({ document, progress, pages: [{ n: 1, name: "受付", title: "", hidden: held.hidden, left: held.left, ratio: 1.5, written: held.written, drafts, questions: 0 }] });
  }
  const said: unknown = typeof init.body === "string" ? JSON.parse(init.body) : undefined;
  sent.push({ url, body: said });
  if (url.endsWith("/reviewed")) {
    held.reviewed = (said as { reviewed: boolean }).reviewed;
    return Response.json({ document: { ...document, reviewed: held.reviewed } });
  }
  if (url.endsWith("/send")) {
    if (drafts > 0) held.reviewed = false;
    held.comments = held.comments.map((c) => ({ ...c, sent: true }));
    return Response.json({ sent: drafts, queued: held.queued && drafts > 0 });
  }
  const { mark, comments } = said as { mark: string; comments: Comment[] };
  if (mark !== held.mark && comments.some((c) => c.id === 0 && c.from > 0)) return new Response("the document was rewritten meanwhile", { status: 409 });
  const before = held.comments.filter((c) => c.sent);
  held.comments = [...before, ...comments.map((c, i) => ({ ...c, id: before.length + i + 1, marks: ["p1s1"], sent: false, result: "" as const, answer: "", after: 0 }))];
  return Response.json({ view: view() });
}

beforeEach(() => {
  held = { mark: "a", body, comments: [], questions: [], written: true, hidden: false, left: false, reviewed: false, handed: false, queued: false };
  sent = [];
  Element.prototype.scrollIntoView = vi.fn();
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => Promise.resolve().then(() => answer(url, init)));
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

async function show() {
  render(
    <StrictMode>
      <DocumentScreen id={7} page={1} />
    </StrictMode>,
  );
  await screen.findByRole("region", { name: "Document" });
}

async function comment(button: string, said: string) {
  fireEvent.click(await screen.findByRole("button", { name: button }));
  fireEvent.change(screen.getByRole("textbox", { name: "Comment" }), { target: { value: said } });
  fireEvent.keyDown(screen.getByRole("textbox", { name: "Comment" }), { key: "Enter", metaKey: true });
}

it("shows the page's document beside its picture, with its footnotes", async () => {
  await show();
  expect(await screen.findByRole("heading", { name: "受付", level: 1 })).toBeDefined();
  expect(screen.getByRole("cell", { name: "窓口" })).toBeDefined();
  expect(screen.getByText("原本")).toBeDefined();
  expect(screen.getByText("[1]", { selector: "sup" }).title).toBe("原本");
  expect(screen.getByRole("img", { name: "Page 1 of the file" }).getAttribute("src")).toBe("api/documents/7/pages/1/picture");
  expect(screen.queryByText(/isn't written yet/)).toBeNull();
});

it("takes no comment before the page is read", async () => {
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => (url === "api/documents/7/pages/1" ? new Promise(() => undefined) : Promise.resolve().then(() => answer(url, init))));
  await show();
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Comment on the page" }).disabled).toBe(true);
});

it("says in the header what the document's pane is doing", async () => {
  await show();
  expect(await screen.findByText("Pane working")).toBeDefined();
});

it("lights on the picture where a block comes from", async () => {
  await show();
  const block = (await screen.findByText(/申込書を出す/)).closest("section");
  if (block === null) throw new Error("no block");
  fireEvent.pointerEnter(block);
  const lit = document.querySelector<HTMLElement>("[data-spot]");
  expect([lit?.style.left, lit?.style.top, lit?.style.width, lit?.style.height]).toEqual(["10%", "20%", "50%", "25%"]);
});

it("keeps a comment on a block under it, and sends it", async () => {
  await show();
  await comment("Comment on this table", "列が足りない");
  expect(await screen.findByText("列が足りない", { selector: "p" })).toBeDefined();
  expect(sent[0]).toMatchObject({ url: "api/documents/7/pages/1/comments", body: { mark: "a", comments: [{ id: 0, from: 5, to: 5, what: "table", said: "列が足りない" }] } });
  expect(screen.getByText("The whole table").closest("[data-added]")?.previousElementSibling?.querySelector("table")).not.toBeNull();
  const send = await screen.findByRole("button", { name: "Send feedback (1)" }, { timeout: 3000 });
  fireEvent.click(send);
  const line = await screen.findByRole("region", { name: "Sent feedback" });
  expect(line.textContent).toContain("Sent 1 comment to Claude. What was done about each shows here. If nothing happens, paste this line into Claude Code:");
  expect(within(line).getByText("/docslice:slice /d/book.xlsx /d/work")).toBeDefined();
  expect(await screen.findByText("Waiting", {}, { timeout: 3000 })).toBeDefined();
});

it("says comments sent went to herdr, with no line to paste, when the app queued their answering", async () => {
  held.queued = true;
  await show();
  await comment("Comment on this table", "列が足りない");
  fireEvent.click(await screen.findByRole("button", { name: "Send feedback (1)" }, { timeout: 3000 }));
  const line = await screen.findByRole("region", { name: "Sent feedback" });
  expect(line.textContent).toContain("Sent 1 comment to herdr, where Claude Code answers them. What was done about each shows here.");
  expect(within(line).queryByText("/docslice:slice /d/book.xlsx /d/work")).toBeNull();
});

it("comments on a right-clicked block from the menu, reached by key", async () => {
  await show();
  fireEvent.contextMenu(await screen.findByRole("cell", { name: "窓口" }));
  const menu = screen.getByRole("menu");
  expect(within(menu).getAllByRole("menuitem").map((item) => item.textContent)).toEqual(["Comment on this table", "Comment on the page", "Show in the file", "Copy text"]);
  fireEvent.keyDown(menu, { key: "ArrowDown" });
  expect(document.activeElement?.textContent).toBe("Comment on this table");
  if (document.activeElement !== null) fireEvent.click(document.activeElement);
  expect(screen.queryByRole("menu")).toBeNull();
  expect(screen.getByRole("textbox", { name: "Comment" })).toBe(document.activeElement);
});

it("comments on a line of the Markdown, and lists every comment in the Comments tab", async () => {
  await show();
  fireEvent.click(await screen.findByRole("tab", { name: "Markdown" }));
  const line = await screen.findByText("申込書を出す<sup>[1]</sup>");
  expect(line.dataset.from).toBe("3");
  fireEvent.contextMenu(line);
  fireEvent.click(within(screen.getByRole("menu")).getByRole("menuitem", { name: "Comment on this line" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Comment" }), { target: { value: "注の書き方が違う" } });
  fireEvent.keyDown(screen.getByRole("textbox", { name: "Comment" }), { key: "Enter", metaKey: true });
  expect(await screen.findByText("注の書き方が違う", { selector: "p" })).toBeDefined();
  expect(sent[0]).toMatchObject({ body: { comments: [{ from: 3, to: 3, what: "line", said: "注の書き方が違う" }] } });
  expect(screen.getByText("The whole line").closest("[data-added]")?.parentElement?.previousElementSibling).toBe(line);
  fireEvent.click(screen.getByRole("tab", { name: /^Comments\s*1$/ }));
  expect(screen.queryByRole("heading", { name: "受付" })).toBeNull();
  expect(screen.getByText("注の書き方が違う", { selector: "p" })).toBeDefined();
});

it("keeps the tab chosen when another page is shown", async () => {
  const at = (page: number) => (
    <StrictMode>
      <DocumentScreen id={7} page={page} />
    </StrictMode>
  );
  const { rerender } = render(at(1));
  fireEvent.click(await screen.findByRole("tab", { name: "Markdown" }));
  rerender(at(2));
  expect(screen.getByRole("tab", { name: "Markdown" }).getAttribute("aria-selected")).toBe("true");
  fireEvent.click(screen.getByRole("tab", { name: /^Comments/ }));
  rerender(at(1));
  expect(screen.getByRole("tab", { name: /^Comments/ }).getAttribute("aria-selected")).toBe("true");
});

it("answers the agent's question with one of its options, or in the person's words", async () => {
  held.questions = [{ id: 1, from: 3, to: 3, marks: ["p1s1"], text: "いつの費用?", options: ["今年", "来年"] }];
  await show();
  fireEvent.click(await screen.findByRole("button", { name: "来年" }));
  await waitFor(() => {
    expect(sent[0]).toMatchObject({ body: { comments: [{ ask: 1, said: "来年", from: 0 }] } });
  });
  fireEvent.click(await screen.findByRole("button", { name: "Delete" }));
  fireEvent.click(await screen.findByRole("button", { name: "Something else…" }));
  expect(screen.getByRole("textbox", { name: "Answer" })).toBeDefined();
});

it("answers what was asked back, and tells what was done about the rest", async () => {
  const one = { from: 3, to: 3, what: "", quote: "申込書", nth: 0, said: "見やすく", marks: ["p1s1"], sent: true, reply: 0, ask: 0, after: 2 };
  held.comments = [
    { ...one, id: 1, result: "asked", answer: "どこが?" },
    { ...one, id: 2, said: "枚数も", result: "done", answer: "2 枚と書いた" },
  ];
  await show();
  const questions = (await screen.findByRole("heading", { name: "Questions for you" })).parentElement;
  expect(questions?.textContent).toContain("どこが?");
  const past = screen.getByRole("heading", { name: "Sent before" }).parentElement;
  expect(past?.textContent).toContain("Done");
  expect(past?.textContent).not.toContain("見やすく");
  fireEvent.click(screen.getByRole("button", { name: "Answer…" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Answer" }), { target: { value: "表" } });
  fireEvent.click(screen.getByRole("button", { name: "Answer" }));
  await waitFor(() => {
    expect(sent[0]).toMatchObject({ body: { comments: [{ reply: 1, said: "表" }] } });
  });
});

it("goes on from any comment sent as one thread, read from the top down", async () => {
  const one = { from: 3, to: 3, what: "", quote: "申込書", nth: 0, marks: ["p1s1"], sent: true, ask: 0 };
  held.comments = [
    { ...one, id: 1, said: "枚数も", reply: 0, result: "done", answer: "2 枚と書いた", after: 1 },
    { ...one, id: 2, said: "見やすく", reply: 0, result: "", answer: "", after: 0 },
    { ...one, from: 0, to: 0, quote: "", id: 3, said: "3 枚では?", reply: 1, result: "kept", answer: "資料は 2 枚", after: 3 },
  ];
  held.body = "# 申込\n"; // the words they were about are gone
  await show();
  const [last, before] = await screen.findAllByRole("list", { name: "Thread" });
  if (last === undefined || before === undefined) throw new Error("not two threads");
  const turns = (of: HTMLElement) => within(of).getAllByRole("listitem").map((item) => item.textContent);
  expect(turns(last)).toEqual(["You枚数も", "ClaudeDone2 枚と書いた", "You3 枚では?", "ClaudeNot changed資料は 2 枚"]);
  expect(turns(before)).toEqual(["YouWaiting見やすく"]);
  const reply = screen.getAllByRole("button", { name: "Reply…" })[0];
  if (reply === undefined) throw new Error("no way to reply");
  fireEvent.click(reply);
  fireEvent.change(screen.getByRole("textbox", { name: "Reply" }), { target: { value: "わかった" } });
  fireEvent.click(screen.getByRole("button", { name: "Reply" }));
  await waitFor(() => {
    expect(sent[0]).toMatchObject({ body: { comments: [{ id: 0, from: 0, reply: 3, said: "わかった" }] } });
  });
  await waitFor(() => {
    expect(turns(last).at(-1)).toBe("YouNot sentわかった");
  });
  expect(screen.getAllByRole("button", { name: "Reply…" })).toHaveLength(1); // the other thread's
});

it("keeps what was written when the document is rewritten meanwhile, as of the whole page", async () => {
  await show();
  fireEvent.click(await screen.findByRole("button", { name: "Comment on this table" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Comment" }), { target: { value: "列が足りない" } });
  held = { ...held, mark: "b", body: "# 申込\n" };
  await act(() => new Promise((resolve) => setTimeout(resolve, 2200)));
  expect(screen.getByRole("heading", { name: "受付", level: 1 })).toBeDefined(); // as it was, while it is written on
  fireEvent.click(screen.getByRole("button", { name: "Comment" }));
  expect((await screen.findByRole("alert")).textContent).toContain("rewritten meanwhile");
  expect(await screen.findByRole("heading", { name: "申込", level: 1 })).toBeDefined();
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Comment" }).value).toBe("列が足りない");
  fireEvent.click(screen.getByRole("button", { name: "Comment" }));
  await waitFor(() => {
    expect(sent.at(-1)).toMatchObject({ body: { mark: "b", comments: [{ from: 0, to: 0, what: "table", said: "列が足りない" }] } });
  });
});

it("does not leave a comment half written for another", async () => {
  await show();
  fireEvent.click(await screen.findByRole("button", { name: "Comment on the page" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Comment" }), { target: { value: "日付" } });
  fireEvent.click(screen.getByRole("button", { name: "Comment on this table" }));
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Comment" }).value).toBe("日付");
  expect(screen.getByRole("alert").textContent).toBe("Finish the comment you are writing first.");
});

it("sets a hidden page that is left out apart, and says why it is not written", async () => {
  held = { ...held, hidden: true, written: false };
  await show();
  expect(within(await screen.findByRole("region", { name: "Left out" })).getByRole("link").textContent).toContain("受付");
  expect(await screen.findByText(/hidden in the file, so it is left out/)).toBeDefined();
  expect(screen.queryByText("/docslice:slice /d/book.xlsx /d/work")).toBeNull();
});

it("sets a page Claude left out apart, and says why it is not written", async () => {
  held = { ...held, left: true, written: false };
  await show();
  expect(within(await screen.findByRole("region", { name: "Left out" })).getByRole("link").textContent).toContain("Nothing on it to write");
  expect(await screen.findByText(/found nothing on this page to write/)).toBeDefined();
  expect(screen.queryByText("/docslice:slice /d/book.xlsx /d/work")).toBeNull();
});

it("takes a comment on a page that is not written, and sends it", async () => {
  held = { ...held, left: true, written: false };
  await show();
  expect(await screen.findByText(/comment on the page and send it/)).toBeDefined();
  await comment("Comment on the page", "これも書いて");
  expect(await screen.findByText("これも書いて", { selector: "p" })).toBeDefined();
  expect(sent[0]).toMatchObject({ url: "api/documents/7/pages/1/comments", body: { mark: "", comments: [{ id: 0, from: 0, to: 0, said: "これも書いて" }] } });
  expect(await screen.findByRole("button", { name: "Send feedback (1)" }, { timeout: 3000 })).toBeDefined();
});

it("lists a hidden page that was written with the others", async () => {
  held.hidden = true;
  await show();
  expect(screen.getByRole("navigation", { name: "Pages" }).textContent).toContain("Hidden in the file");
  expect(screen.queryByRole("region", { name: "Left out" })).toBeNull();
});

it("says how to begin when nothing is written", async () => {
  held.written = false;
  await show();
  expect(await screen.findByText(/Paste this line into Claude Code to begin/)).toBeDefined();
  expect(screen.getByText("/docslice:slice /d/book.xlsx /d/work")).toBeDefined();
});

it("says a document handed to herdr was sent there, with no line to paste, when nothing is written", async () => {
  held.written = false;
  held.handed = true;
  await show();
  expect(await screen.findByText("Nothing is written yet. It was sent to herdr, where Claude Code slices it; its pages show here as they are written.")).toBeDefined();
  expect(screen.queryByText("/docslice:slice /d/book.xlsx /d/work")).toBeNull();
});

it("marks a written document reviewed, and takes the mark off", async () => {
  await show();
  const mark = await screen.findByRole("button", { name: "Mark reviewed" });
  await waitFor(() => {
    expect(mark.hasAttribute("disabled")).toBe(false);
  });
  fireEvent.click(mark);
  const marked = await screen.findByRole("button", { name: "Reviewed ✓" });
  expect(marked.getAttribute("aria-pressed")).toBe("true");
  expect(sent).toEqual([{ url: "api/documents/7/reviewed", body: { reviewed: true } }]);
  fireEvent.click(marked);
  expect((await screen.findByRole("button", { name: "Mark reviewed" })).getAttribute("aria-pressed")).toBe("false");
  expect(sent.at(-1)).toEqual({ url: "api/documents/7/reviewed", body: { reviewed: false } });
});

it("lets a document with comments not sent, or not written, wait to be marked reviewed", async () => {
  held.written = false;
  await show();
  const mark = await screen.findByRole("button", { name: "Mark reviewed" });
  await waitFor(() => {
    expect(mark.title).toBe("Every page has to be written first.");
  });
  expect(mark.hasAttribute("disabled")).toBe(true);
});

it("saves the document as the person edits it", async () => {
  await show();
  fireEvent.click(await screen.findByRole("button", { name: "Edit" }));
  const box = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "The document's Markdown" });
  expect(box.value).toContain("[^1]: 原本");
  fireEvent.change(box, { target: { value: box.value.replace("# 受付", "# 受付の窓口") } });
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByRole("heading", { name: "受付の窓口", level: 1 })).toBeDefined();
  expect(screen.queryByRole("textbox", { name: "The document's Markdown" })).toBeNull();
});

it("keeps what was edited when the document was rewritten meanwhile, and says so", async () => {
  await show();
  fireEvent.click(await screen.findByRole("button", { name: "Edit" }));
  const box = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "The document's Markdown" });
  fireEvent.change(box, { target: { value: "# 別の題\n" } });
  held.mark = "b";
  fireEvent.click(screen.getByRole("link", { name: "Documents" }));
  expect(screen.getByRole("alert").textContent).toContain("Save what you edited");
  fireEvent.keyDown(box, { key: "s", metaKey: true });
  await waitFor(() => {
    expect(screen.getByRole("alert").textContent).toContain("rewritten meanwhile");
  });
  expect(box.value).toBe("# 別の題\n");
  fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(await screen.findByRole("heading", { name: "受付", level: 1 })).toBeDefined();
});
