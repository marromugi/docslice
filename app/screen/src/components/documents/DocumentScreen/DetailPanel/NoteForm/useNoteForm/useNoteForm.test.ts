// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { useNoteForm } from "./useNoteForm";

afterEach(cleanup);

const box: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "" };
const selected = { area: { n: 2, kind: "flow", label: "", box: null, pageMdLines: null }, box };

/** The form on area 2, with the words the draft holds for it; undefined when it holds none. */
function form(kept?: string) {
  const onNote = vi.fn();
  const notes = (words?: string) => new Map(words === undefined ? [] : [[2, words]]);
  const { result, rerender } = renderHook((now: ReadonlyMap<number, string>) => useNoteForm(selected, now, onNote), { initialProps: notes(kept) });
  return {
    onNote,
    write: (words: string) => {
      act(() => {
        result.current.write(words);
      });
    },
    draft: (words?: string) => {
      rerender(notes(words));
    },
    add: () => {
      result.current.add();
    },
    shows: () => [result.current.text, result.current.replaces],
    canAdd: () => result.current.canAdd,
  };
}

it("starts again from the draft's words when they change and nothing was typed", () => {
  const f = form("old");
  f.draft("mine");
  expect(f.shows()).toEqual(["mine", null]);
  const empty = form();
  empty.draft("mine");
  expect(empty.shows()).toEqual(["mine", null]);
});

it("warns of no words it has shown itself", () => {
  const f = form("old");
  f.draft("mine");
  f.write("mine and more");
  expect(f.shows()).toEqual(["mine and more", null]);
});

it("keeps words typed and shows those they would replace, whether or not the draft held a note before", () => {
  for (const before of ["old", undefined]) {
    const f = form(before);
    f.write("typed");
    f.draft("mine");
    expect(f.shows()).toEqual(["typed", "mine"]);
  }
});

it("keeps words typed back to those the form started from, and an emptied form empty", () => {
  const f = form("old");
  f.write("old and more");
  f.draft("mine");
  f.write("old");
  expect(f.shows()).toEqual(["old", "mine"]);
  const empty = form();
  empty.write("typed");
  empty.draft("mine");
  empty.write("");
  expect(empty.shows()).toEqual(["", "mine"]);
});

it("keeps the words of a note taken out when another box comes to the area, typed over in between or not", () => {
  const f = form("old");
  f.draft(undefined);
  f.draft("mine");
  expect(f.shows()).toEqual(["old", "mine"]);
  const typed = form("old");
  typed.write("typed");
  typed.draft(undefined);
  typed.write("old");
  typed.draft("mine");
  expect(typed.shows()).toEqual(["old", "mine"]);
});

it("leaves what is written when the box on the area has no words", () => {
  const f = form("old");
  f.draft("");
  expect(f.shows()).toEqual(["old", null]);
});

it("warns no more once the draft holds what is written, and starts from it at the next change", () => {
  const f = form("old");
  f.write("typed");
  f.draft("mine");
  f.draft("typed");
  expect(f.shows()).toEqual(["typed", null]);
  f.draft("other");
  expect(f.shows()).toEqual(["other", null]);
});

it("warns of nothing while what is written is what the draft holds", () => {
  const f = form("old");
  f.write("typed");
  f.draft("mine");
  f.write("mine");
  expect([...f.shows(), f.canAdd()]).toEqual(["mine", null, false]);
});

it("adds the words without the space around them, and never an empty note", () => {
  const f = form("old");
  f.write("  a \n");
  f.add();
  expect(f.onNote).toHaveBeenCalledWith({ ...box, said: "a" });
  f.write(" ");
  expect(f.canAdd()).toBe(false);
});
