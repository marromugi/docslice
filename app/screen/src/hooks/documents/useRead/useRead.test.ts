// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import type { Read } from "@/lib/documents/getJson";
import { useRead } from "./useRead";

afterEach(cleanup);

/** A read whose answer is given by hand, and the signal it was asked with. */
function pending() {
  let answer: (result: Read<string>) => void = () => undefined;
  let asked: AbortSignal | undefined;
  const read = (signal: AbortSignal) => {
    asked = signal;
    return new Promise<Read<string>>((resolve) => {
      answer = resolve;
    });
  };
  return {
    read,
    answer: (result: Read<string>) => {
      answer(result);
    },
    signal: () => asked,
  };
}

it("says loading, then what the read answered", async () => {
  const first = pending();
  const { result } = renderHook(() => useRead(first.read));
  expect(result.current).toEqual({ status: "loading" });
  await act(async () => {
    first.answer({ ok: true, value: "page 1" });
    await Promise.resolve();
  });
  expect(result.current).toEqual({ status: "loaded", value: "page 1" });
});

it("says why a read failed", async () => {
  const first = pending();
  const { result } = renderHook(() => useRead(first.read));
  await act(async () => {
    first.answer({ ok: false, failure: "missing" });
    await Promise.resolve();
  });
  expect(result.current).toEqual({ status: "failed", failure: "missing" });
});

it("drops an earlier read's answer once read changes, and aborts it", async () => {
  const first = pending();
  const second = pending();
  const { result, rerender } = renderHook(({ read }) => useRead(read), { initialProps: { read: first.read } });
  await act(async () => {
    first.answer({ ok: true, value: "page 1" });
    await Promise.resolve();
  });
  rerender({ read: second.read });
  expect(result.current).toEqual({ status: "loading" });
  expect(first.signal()?.aborted).toBe(true);
  await act(async () => {
    second.answer({ ok: true, value: "page 2" });
    await Promise.resolve();
  });
  expect(result.current).toEqual({ status: "loaded", value: "page 2" });
});
