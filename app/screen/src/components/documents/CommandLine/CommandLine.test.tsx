// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { CommandLine } from "./CommandLine";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function clipboard(writeText: (text: string) => Promise<void>) {
  vi.stubGlobal("navigator", { clipboard: { writeText } });
}

it("shows the command and copies it", async () => {
  const writeText = vi.fn(() => Promise.resolve());
  clipboard(writeText);
  render(<CommandLine command="/docslice:slice /d/book.xlsx /d/work" />);
  expect(screen.getByText("/docslice:slice /d/book.xlsx /d/work")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Copy" }));
  expect(await screen.findByRole("button", { name: "Copied" })).toBeDefined();
  expect(writeText).toHaveBeenCalledWith("/docslice:slice /d/book.xlsx /d/work");
});

it("tells the person to copy by hand when the browser refuses", async () => {
  clipboard(() => Promise.reject(new DOMException("denied", "NotAllowedError")));
  render(<CommandLine command="/docslice:slice /d/book.xlsx /d/work" />);
  fireEvent.click(screen.getByRole("button", { name: "Copy" }));
  expect(await screen.findByText("The browser didn't allow copying: select the line and copy it.")).toBeDefined();
});

it("shows only the button when the line is hidden, and the line once copying fails", async () => {
  clipboard(() => Promise.reject(new DOMException("denied", "NotAllowedError")));
  render(<CommandLine command="/docslice:slice /d/book.xlsx /d/work" hideCommand />);
  expect(screen.queryByText("/docslice:slice /d/book.xlsx /d/work")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Copy" }));
  expect(await screen.findByText("/docslice:slice /d/book.xlsx /d/work")).toBeDefined();
});
