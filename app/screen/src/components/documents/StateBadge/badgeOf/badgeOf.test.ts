import { expect, it } from "vitest";
import { badgeOf } from "./badgeOf";

const at = new Date(Date.UTC(2026, 11, 12));

it("says it is checking, or that the progress is unknown", () => {
  expect(badgeOf({ status: "loading" })).toEqual({ tone: "neutral", text: "Checking…" });
  expect(badgeOf({ status: "failed", failure: "server" })).toEqual({ tone: "neutral", text: "Progress unknown" });
});

it("tells each state of the newest run", () => {
  expect(badgeOf({ status: "loaded", progress: { state: "none", runs: [] } })).toEqual({ tone: "neutral", text: "Not started" });
  expect(badgeOf({ status: "loaded", progress: { state: "running", cmd: "build", pages: [1, 2, 3], pagesDone: [1], lastAt: at, runs: [] } })).toEqual({
    tone: "accent",
    text: "Running build · 1/3",
  });
  expect(badgeOf({ status: "loaded", progress: { state: "running", cmd: "document", pages: null, pagesDone: [], lastAt: at, runs: [] } })).toEqual({
    tone: "accent",
    text: "Running document",
  });
  expect(badgeOf({ status: "loaded", progress: { state: "done", cmd: "build", endedAt: at, runs: [] } })).toEqual({ tone: "success", text: "Done: build" });
  expect(badgeOf({ status: "loaded", progress: { state: "failed", cmd: "grid", error: "x", endedAt: at, runs: [] } })).toEqual({
    tone: "danger",
    text: "Failed in grid",
  });
});
