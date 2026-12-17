// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import type { Progress } from "@/lib/documents/readProgress";
import { NotWritten } from "./NotWritten";

afterEach(() => {
  cleanup();
});

const document = { id: 7, name: "book.xlsx", file: "/d/book.xlsx", work: "/d/work", folder: "", kept: true, reviewed: false, handed: false, createdAt: new Date(Date.UTC(2026, 11, 11, 8)) };
const handed = { ...document, handed: true };
const line = "/docslice:slice /d/book.xlsx /d/work";

function progress(state: Progress["state"]): Progress {
  return { state, pages: 2, written: state === "writing" ? 1 : 0, drafts: 0, waiting: 0, questions: 0 };
}

it.each([
  ["none", "Nothing is written yet. It was sent to herdr, where Claude Code slices it; its pages show here as they are written."],
  ["writing", "This page isn't written yet. The document was sent to herdr, where Claude Code slices it; the page shows here as soon as it is written."],
] as const)("says a document handed to herdr, %s, was sent there, with no line to paste", (state, said) => {
  render(<NotWritten document={handed} progress={progress(state)} />);
  expect(screen.getByText(said)).toBeDefined();
  expect(screen.queryByText(line)).toBeNull();
});

it.each([
  ["none", "Nothing is written yet. Paste this line into Claude Code to begin:"],
  ["writing", "This page isn't written yet. It shows here as soon as it is. If nothing is writing it, paste this line into Claude Code:"],
] as const)("gives the line to paste for a document not handed to herdr, %s", (state, said) => {
  render(<NotWritten document={document} progress={progress(state)} />);
  expect(screen.getByText(said)).toBeDefined();
  expect(screen.getByText(line)).toBeDefined();
});

it("gives the line to paste for a document an earlier docslice made, even one handed to herdr", () => {
  render(<NotWritten document={handed} progress={progress("older")} />);
  expect(screen.getByText(/made by an earlier version of docslice/)).toBeDefined();
  expect(screen.getByText(line)).toBeDefined();
});
