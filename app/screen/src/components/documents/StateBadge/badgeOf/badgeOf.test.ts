import { expect, it } from "vitest";
import { badgeOf } from "./badgeOf";

const written = { state: "written", pages: 4, written: 4, drafts: 0, waiting: 0, questions: 0, handed: false } as const;

it.each([
  [{ ...written, state: "none" as const }, "neutral", "Not started"],
  [{ ...written, state: "older" as const }, "neutral", "Made by an earlier version"],
  [{ ...written, state: "writing" as const, written: 1 }, "accent", "Written 1/4"],
  [written, "success", "Written"],
  [{ ...written, waiting: 1 }, "accent", "1 comment with Claude"],
  [{ ...written, waiting: 3, questions: 2 }, "warning", "2 questions"],
])("tells %j", (progress, tone, text) => {
  expect(badgeOf({ status: "loaded", progress })).toEqual({ tone, text });
});

it("tells that it is not known yet, or not to be had", () => {
  expect(badgeOf({ status: "loading" }).text).toBe("Checking…");
  expect(badgeOf({ status: "failed", failure: "server" }).text).toBe("Progress unknown");
});
