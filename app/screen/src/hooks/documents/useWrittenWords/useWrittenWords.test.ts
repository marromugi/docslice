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
});
