import { expect, it } from "vitest";
import type { ProgressState } from "@/hooks/documents/useProgresses";
import type { Progress } from "@/lib/documents/readProgress";
import { type Status, statusOf } from "./statusOf";

const written: Progress = { state: "written", pages: 2, written: 2, drafts: 0, waiting: 0, questions: 0, handed: false };
const loaded = (progress: Partial<Progress>): ProgressState => ({ status: "loaded", progress: { ...written, ...progress } });

it.each<[string, boolean, ProgressState, Status]>([
  ["still being read", true, { status: "loading" }, "checking"],
  ["whose progress can't be had", true, { status: "failed", failure: "unreachable" }, "unknown"],
  ["not opened yet", false, loaded({ state: "none", pages: 0, written: 0 }), "notStarted"],
  ["made by an earlier version", false, loaded({ state: "older" }), "notStarted"],
  ["being written", false, loaded({ state: "writing", written: 1 }), "withClaude"],
  ["asked a question while being written", false, loaded({ state: "writing", written: 1, questions: 1 }), "questions"],
  ["written, with a question for the person", true, loaded({ questions: 2, waiting: 1 }), "questions"],
  ["written, with comments sent", true, loaded({ waiting: 1 }), "withClaude"],
  ["written and not marked", false, loaded({}), "toReview"],
  ["written, with comments not sent", false, loaded({ drafts: 1 }), "toReview"],
  ["marked, with comments written since", true, loaded({ drafts: 1 }), "toReview"],
  ["written and marked", true, loaded({}), "reviewed"],
])("puts a document %s in its section", (_, reviewed, state, status) => {
  expect(statusOf(reviewed, state)).toBe(status);
});
