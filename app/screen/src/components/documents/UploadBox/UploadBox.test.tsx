// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { wasSentToHerdr } from "@/lib/documents/sentToHerdr";
import { UploadBox } from "./UploadBox";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

const sent = { id: 4, name: "book.xlsx", file: "/d/doc-1/book.xlsx", work: "/d/doc-1/work", folder: "", kept: true, reviewed: false, createdAt: "2026-12-11T08:00:00Z" };

/** Stubs fetch with one that answers when the returned function is called. */
function holdAnswer() {
  let answer: (r: Response) => void = () => {
    throw new Error("fetch was not called");
  };
  const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(
    () =>
      new Promise<Response>((resolve) => {
        answer = resolve;
      }),
  );
  vi.stubGlobal("fetch", fetch);
  return {
    fetch,
    answer: (r: Response) => {
      answer(r);
    },
  };
}

function input(): HTMLInputElement {
  const el = screen.getByLabelText("choose one");
  if (!(el instanceof HTMLInputElement)) throw new Error("the chooser is not an input");
  return el;
}

const book = new File(["PK"], "book.xlsx");

it("accepts only .xlsx, .pptx and .docx in the chooser", () => {
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  expect(input().accept).toBe(".xlsx,.pptx,.docx");
});

it("says it is adding the chosen file, then that it is added, and tells the list", async () => {
  const { fetch, answer } = holdAnswer();
  const onAdded = vi.fn();
  render(<UploadBox folder="" onAdded={onAdded} />);
  fireEvent.change(input(), { target: { files: [book] } });
  expect(screen.getByRole("status").textContent).toBe("Adding book.xlsx…");
  expect(input().disabled).toBe(true);
  expect(fetch).toHaveBeenCalledTimes(1);

  answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 201 }));
  expect(await screen.findByText(/^Added book\.xlsx\. Copy its command below/)).toBeDefined();
  expect(screen.getByRole("status").classList.contains("text-error")).toBe(false);
  expect(onAdded).toHaveBeenCalledTimes(1);
  expect(input().disabled).toBe(false);
});

it("says a file added was sent to herdr when the app queued its slicing, and notes it for the document's screen", async () => {
  const { answer } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  fireEvent.change(input(), { target: { files: [book] } });
  answer(new Response(JSON.stringify({ document: sent, queued: true }), { status: 201 }));
  expect(await screen.findByText("Added book.xlsx and sent it to herdr, where Claude Code slices it.")).toBeDefined();
  expect(wasSentToHerdr({ id: 4, createdAt: new Date(sent.createdAt) })).toBe(true);
});

it("notes nothing for the document's screen when the app queued nothing", async () => {
  const { answer } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  fireEvent.change(input(), { target: { files: [book] } });
  answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 201 }));
  expect(await screen.findByText(/^Added book\.xlsx\. Copy its command below/)).toBeDefined();
  expect(wasSentToHerdr({ id: 4, createdAt: new Date(sent.createdAt) })).toBe(false);
});

it("says the file wasn't added when its folder holds one of that name", async () => {
  const { fetch, answer } = holdAnswer();
  const onAdded = vi.fn();
  render(<UploadBox folder="見積" onAdded={onAdded} />);
  fireEvent.change(input(), { target: { files: [book] } });
  const [, init] = fetch.mock.calls[0] ?? [];
  expect(init?.body instanceof FormData ? init.body.get("folder") : undefined).toBe("見積");
  answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 200 }));
  expect(await screen.findByText("book.xlsx wasn't added: a file of that name is already here.")).toBeDefined();
  expect(screen.getByRole("status").classList.contains("text-error")).toBe(true);
  expect(onAdded).toHaveBeenCalledTimes(1);
});

it("takes a dropped file", async () => {
  const { fetch, answer } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  const box = screen.getByRole("region", { name: "Add a document" });
  fireEvent.dragOver(box, { dataTransfer: { files: [book] } });
  expect(box.classList.contains("border-accent")).toBe(true);
  fireEvent.drop(box, { dataTransfer: { files: [book] } });
  expect(box.classList.contains("border-accent")).toBe(false);
  expect(fetch).toHaveBeenCalledTimes(1);
  answer(new Response(JSON.stringify({ document: sent, queued: false }), { status: 201 }));
  expect(await screen.findByText(/^Added book\.xlsx\./)).toBeDefined();
});

it("keeps the drop from opening the file in the browser, and clears the highlight when the drag leaves", () => {
  holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  const box = screen.getByRole("region", { name: "Add a document" });
  expect(fireEvent.dragOver(box, { dataTransfer: { files: [book] } })).toBe(false);
  expect(box.classList.contains("border-accent")).toBe(true);
  fireEvent.dragLeave(box, { relatedTarget: document.body });
  expect(box.classList.contains("border-accent")).toBe(false);
  expect(fireEvent.drop(box, { dataTransfer: { files: [book] } })).toBe(false);
});

it("lets the same file be chosen again", () => {
  holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  const chooser = input();
  const value = vi.spyOn(chooser, "value", "set");
  fireEvent.change(chooser, { target: { files: [book] } });
  expect(value).toHaveBeenCalledWith("");
});

it("sends one file when two are dropped before the page shows the first", () => {
  const { fetch } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  const box = screen.getByRole("region", { name: "Add a document" });
  act(() => {
    fireEvent.drop(box, { dataTransfer: { files: [book] } });
    fireEvent.drop(box, { dataTransfer: { files: [new File(["PK"], "deck.pptx")] } });
  });
  expect(fetch).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("status").textContent).toBe("Adding book.xlsx…");
});

it("sends nothing when more than one file is dropped, and says why", () => {
  const { fetch } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  fireEvent.drop(screen.getByRole("region", { name: "Add a document" }), { dataTransfer: { files: [book, new File(["PK"], "deck.pptx")] } });
  expect(fetch).not.toHaveBeenCalled();
  expect(screen.getByRole("status").textContent).toBe("Drop one file at a time.");
  expect(screen.getByRole("status").classList.contains("text-error")).toBe(true);
});

it("sends nothing while a file is still being added", () => {
  const { fetch } = holdAnswer();
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  const box = screen.getByRole("region", { name: "Add a document" });
  fireEvent.drop(box, { dataTransfer: { files: [book] } });
  fireEvent.drop(box, { dataTransfer: { files: [new File(["PK"], "deck.pptx")] } });
  expect(fetch).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("status").textContent).toBe("Adding book.xlsx…");
});

it.each([
  [415, "notes.txt can't be added: only .xlsx, .pptx and .docx files can."],
  [413, "notes.txt can't be added: it is larger than 100 MiB, the most the app takes."],
  [403, "The app refused this page. Open the URL docslice-app printed when it started."],
  [500, "The app couldn't save notes.txt. Its terminal says why."],
])("tells the person what to do when the app answers %i, and doesn't tell the list", async (status, message) => {
  const { answer } = holdAnswer();
  const onAdded = vi.fn();
  render(<UploadBox folder="" onAdded={onAdded} />);
  fireEvent.change(input(), { target: { files: [new File(["x"], "notes.txt")] } });
  answer(new Response("refused", { status }));
  expect(await screen.findByText(message)).toBeDefined();
  expect(screen.getByRole("status").classList.contains("text-error")).toBe(true);
  expect(onAdded).not.toHaveBeenCalled();
  expect(input().disabled).toBe(false);
});

it("tells the person to check the app when it can't be reached", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("Failed to fetch")));
  render(<UploadBox folder="" onAdded={vi.fn()} />);
  fireEvent.change(input(), { target: { files: [book] } });
  expect(await screen.findByText("The app can't be reached. Check that docslice-app is still running, then try again.")).toBeDefined();
});
