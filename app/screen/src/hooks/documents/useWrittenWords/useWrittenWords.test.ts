// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { useWrittenWords } from "./useWrittenWords";

afterEach(cleanup);

// What the field shows as the draft changes is held by useNoteForm.test.ts, whose note goes through this hook.
it("keeps what is written while the draft is taking the words before it, and knows those for words it has shown", async () => {
  let answer: (taken: boolean) => void = () => undefined;
  const put = () => new Promise<boolean>((resolve) => (answer = resolve));
  const { result, rerender } = renderHook((kept: string | undefined) => useWrittenWords(kept, put), { initialProps: "old" });
  const write = (text: string) => {
    act(() => {
      result.current.write(text);
    });
  };
  write("two ");
  act(() => {
    result.current.add();
  });
  write("two are");
  await act(async () => {
    rerender("two");
    answer(true);
    await Promise.resolve();
  });
  expect([result.current.text, result.current.replaces, result.current.canAdd]).toEqual(["two are", null, true]);
  rerender("other");
  expect([result.current.text, result.current.replaces]).toEqual(["two are", "other"]);
  // The same words with space after them replace nothing a person would miss.
  write("other ");
  expect([result.current.replaces, result.current.canAdd]).toEqual([null, false]);
});

it("changes what the draft holds, though it has no words yet", () => {
  const adds = (kept: string | undefined) => renderHook(() => useWrittenWords(kept, () => Promise.resolve(true))).result.current.adds;
  expect([adds(undefined), adds("")]).toEqual(["Add to the draft", "Change it in the draft"]);
});
