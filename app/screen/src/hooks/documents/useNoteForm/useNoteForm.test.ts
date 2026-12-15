// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import { useNoteForm } from "./useNoteForm";

afterEach(cleanup);

const box: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "" };
const selected = { area: { n: 2, kind: "flow", label: "", box: null, pageMdLines: null, flow: false, omitted: false }, box };

/** The form on area 2, with the words the draft holds for it; undefined when it holds none. */
function form(kept?: string) {
  let taken = true;
  const onNote = vi.fn<(on: Shown["areas"][number], said: string) => Promise<boolean>>(() => Promise.resolve(taken));
  const notes = (words?: string) => new Map(words === undefined ? [] : [[2, words]]);
  const { result, rerender, unmount } = renderHook((now: ReadonlyMap<number, string>) => useNoteForm(selected, now, onNote), { initialProps: notes(kept) });
  const draft = (words?: string) => {
    rerender(notes(words));
  };
  return {
    onNote,
    unmount,
    draft,
    write: (words: string) => {
      act(() => {
        result.current.write(words);
      });
    },
    /** Adds the note; the draft takes it, or refuses it. */
    add: async (takes: boolean) => {
      taken = takes;
      const said = result.current.text.trim();
      await act(async () => {
        result.current.add();
        if (takes) draft(said);
        await Promise.resolve();
      });
    },
    shows: () => [result.current.text, result.current.replaces],
    canAdd: () => result.current.canAdd,
  };
}

it("follows the draft's words while nothing was written", () => {
  const f = form("old");
  f.draft("mine");
  expect(f.shows()).toEqual(["mine", null]);
  f.draft("third");
  expect(f.shows()).toEqual(["third", null]);
  const empty = form();
  empty.draft("mine");
  expect(empty.shows()).toEqual(["mine", null]);
});

it("keeps what is written through every change of the draft, and shows the words it would replace", () => {
  for (const before of ["old", undefined]) {
    const f = form(before);
    f.write("typed");
    f.draft("mine");
    expect(f.shows()).toEqual(["typed", "mine"]);
    f.draft("third");
    expect(f.shows()).toEqual(["typed", "third"]);
  }
});

it.each(["old", "mine", ""])("keeps %j typed back into the form, as any other words written", (words) => {
  const f = form("old");
  f.write("old and more");
  f.draft("mine");
  f.write(words);
  f.draft("third");
  expect(f.shows()).toEqual([words, "third"]);
});

it.each([undefined, ""])("keeps the draft's words when it lets go of them for %j, as it would words written", (none) => {
  const f = form("old");
  f.draft(none);
  expect(f.shows()).toEqual(["old", null]);
  f.draft("mine");
  expect(f.shows()).toEqual(["old", "mine"]);
});

it("keeps the last words the draft held, followed or added, when it lets go of them", async () => {
  const f = form("old");
  f.draft("mine");
  f.draft(undefined);
  expect(f.shows()).toEqual(["mine", null]);
  const added = form("old");
  added.write("typed");
  await added.add(true);
  added.draft(undefined);
  expect(added.shows()).toEqual(["typed", null]);
});

it("warns through every edit of words it hasn't shown, and of none it showed before the first", () => {
  const empty = form();
  empty.write("a");
  empty.draft("mine");
  empty.write("ab");
  expect(empty.shows()).toEqual(["ab", "mine"]);
  const f = form("old");
  f.write("a");
  f.write("ab");
  expect(f.shows()).toEqual(["ab", null]);
  const back = form("old");
  back.draft(undefined);
  back.write("a");
  back.draft("old");
  expect(back.shows()).toEqual(["a", null]);
});

it("warns of no words it has shown itself, nor of the very words written", () => {
  expect(form("old ").shows()).toEqual(["old ", null]);
  const f = form("old");
  f.draft("mine");
  f.write("mine and more");
  expect(f.shows()).toEqual(["mine and more", null]);
  f.draft("other");
  f.write("other");
  expect([...f.shows(), f.canAdd()]).toEqual(["other", null, false]);
});

it("follows the draft again once it takes the note, and not when it refuses it", async () => {
  const f = form("old");
  f.write("typed");
  await f.add(false);
  f.draft("mine");
  expect(f.shows()).toEqual(["typed", "mine"]);
  await f.add(true);
  expect(f.shows()).toEqual(["typed", null]);
  f.draft("other");
  expect(f.shows()).toEqual(["other", null]);
});

it("adds the words without the space around them, and never an empty note", async () => {
  const f = form("old");
  f.write("  a \n");
  await f.add(true);
  expect(f.onNote).toHaveBeenCalledWith(selected, "a");
  f.write(" ");
  expect(f.canAdd()).toBe(false);
});

/** Numbers below n, the same ones for the same seed. */
function numbers(seed: number) {
  let state = seed;
  return (n: number) => {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0;
    return Math.floor((state / 2 ** 32) * n);
  };
}

it("loses no words written and replaces none unseen, whatever is written, kept, refused and changed in the draft", async () => {
  const words = ["old", "mine", "third", "old ", ""];
  let replaced = 0;
  for (let seed = 1; seed <= 400; seed++) {
    const below = numbers(seed);
    const word = () => words[below(words.length)];
    let draft = below(4) === 0 ? undefined : word();
    const f = form(draft);
    let written: string | null = null;
    const seen = new Set<unknown>();
    const steps = [`draft ${String(draft)}`];
    for (let i = 0; i < 12; i++) {
      for (const shown of f.shows()) seen.add(shown);
      const step = below(5);
      if (step < 2) {
        written = word() ?? "";
        f.write(written);
        steps.push(`write ${written}`);
      } else if (step < 4) {
        draft = below(4) === 0 ? undefined : word();
        f.draft(draft);
        steps.push(`draft ${String(draft)}`);
      } else if (f.canAdd()) {
        const takes = below(2) === 0;
        if (draft !== undefined && draft !== "") {
          expect(seen, steps.join(", ")).toContain(draft);
          replaced++;
        }
        await f.add(takes);
        steps.push(takes ? "taken" : "refused");
        if (takes) {
          draft = f.onNote.mock.lastCall?.[1];
          written = null;
        }
      }
      if (written !== null) expect(f.shows()[0], steps.join(", ")).toBe(written);
    }
    f.unmount();
  }
  expect(replaced).toBeGreaterThan(100);
});
