// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import { rememberSentToHerdr, subscribeSentToHerdr, wasSentToHerdr } from "./sentToHerdr";

afterEach(() => {
  sessionStorage.clear();
});

const made = new Date(Date.UTC(2026, 11, 11, 8));

it("keeps a document noted, and tells who listens", () => {
  const listener = vi.fn();
  const stop = subscribeSentToHerdr(listener);
  expect(wasSentToHerdr({ id: 4, createdAt: made })).toBe(false);
  rememberSentToHerdr({ id: 4, createdAt: made });
  expect(wasSentToHerdr({ id: 4, createdAt: made })).toBe(true);
  expect(listener).toHaveBeenCalledTimes(1);
  stop();
  rememberSentToHerdr({ id: 5, createdAt: made });
  expect(listener).toHaveBeenCalledTimes(1);
});

it("does not take a new document given a deleted one's id for it", () => {
  rememberSentToHerdr({ id: 4, createdAt: made });
  expect(wasSentToHerdr({ id: 4, createdAt: new Date(Date.UTC(2026, 11, 12)) })).toBe(false);
});
