// @vitest-environment jsdom
import { act, cleanup, createEvent, fireEvent, render, screen } from "@testing-library/react";
import { afterAll, afterEach, beforeAll, expect, it, vi } from "vitest";
import type { Document } from "@/lib/documents/parseDocument";
import { DeleteDocument } from "./DeleteDocument";

// jsdom has no modal dialogs: these open and close one as a browser does, by its open attribute.
beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    if (!this.open) return;
    this.open = false;
    this.dispatchEvent(new Event("close"));
  };
});

afterAll(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const book: Document = { id: 4, name: "book.xlsx", file: "/d/book/book.xlsx", work: "/d/book/work", folder: "", kept: true, reviewed: false, handed: false, createdAt: new Date(0) };

/** Shows the button for document, and stubs fetch with one that answers when answer is called. */
function show(document: Document) {
  const answers: ((r: Response) => void)[] = [];
  const fetch = vi.fn(() => new Promise<Response>((resolve) => answers.push(resolve)));
  vi.stubGlobal("fetch", fetch);
  const onChanged = vi.fn();
  render(<DeleteDocument document={document} onChanged={onChanged} />);
  const answer = async (r: Response) => {
    await act(async () => {
      answers.shift()?.(r);
      await Promise.resolve();
    });
  };
  return { fetch, answer, onChanged };
}

const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });
const ask = () => {
  fireEvent.click(button("Delete book.xlsx"));
};

it("deletes nothing until the person agrees, and nothing when they cancel", () => {
  const { fetch, onChanged } = show(book);
  expect(screen.queryByRole("dialog")).toBeNull();
  ask();
  expect(screen.getByRole("dialog", { name: "Delete book.xlsx?" }).textContent).toContain("The app's copy of the file and everything sliced from it will be deleted. This can't be undone.");
  fireEvent.click(button("Cancel"));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(fetch).not.toHaveBeenCalled();
  expect(onChanged).not.toHaveBeenCalled();
});

it("says the person's own file stays where it is", () => {
  show({ ...book, kept: false });
  ask();
  expect(screen.getByRole("dialog").textContent).toContain("The file and its WORK folder stay where they are.");
});

it("asks the app once, holds the dialog while it works, then closes it and tells the list", async () => {
  const { fetch, answer, onChanged } = show(book);
  ask();
  fireEvent.click(button("Delete"));
  expect(fetch.mock.calls).toEqual([["api/documents/4", { method: "DELETE" }]]);
  expect(button("Delete").disabled).toBe(true);
  expect(button("Cancel").disabled).toBe(true);
  const escape = createEvent("cancel", screen.getByRole("dialog"), { cancelable: true });
  fireEvent(screen.getByRole("dialog"), escape);
  expect(escape.defaultPrevented).toBe(true);
  expect(onChanged).not.toHaveBeenCalled();
  await answer(new Response(null, { status: 204 }));
  await vi.waitFor(() => {
    expect(onChanged).toHaveBeenCalledTimes(1);
  });
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("says why it failed in the dialog, and forgets it when asked anew", async () => {
  const { answer, onChanged } = show(book);
  ask();
  fireEvent.click(button("Delete"));
  await answer(new Response("there is no such document\n", { status: 404 }));
  expect((await screen.findByRole("alert")).textContent).toBe("Couldn't delete the document: there is no such document.");
  expect(onChanged).not.toHaveBeenCalled();
  fireEvent.click(button("Delete"));
  expect(screen.queryByRole("alert")).toBeNull();
  await answer(new Response("there is no such document\n", { status: 404 }));
  const escape = createEvent("cancel", screen.getByRole("dialog"), { cancelable: true });
  fireEvent(screen.getByRole("dialog"), escape);
  expect(escape.defaultPrevented).toBe(false);
  fireEvent.click(button("Cancel"));
  expect(onChanged).toHaveBeenCalledTimes(1);
  ask();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("opens again to say why it failed when the dialog was closed meanwhile", async () => {
  const { answer, onChanged } = show(book);
  ask();
  const dialog = screen.getByRole<HTMLDialogElement>("dialog");
  fireEvent.click(button("Delete"));
  act(() => {
    dialog.close();
  });
  expect(screen.queryByRole("dialog")).toBeNull();
  await answer(new Response("", { status: 500 }));
  expect((await screen.findByRole("alert")).textContent).toBe("Couldn't delete the document. The app's terminal says why.");
  expect(screen.getByRole("dialog")).toBe(dialog);
  expect(onChanged).not.toHaveBeenCalled();
});
