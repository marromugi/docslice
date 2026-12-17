import { expect, it } from "vitest";
import type { Progress } from "@/lib/documents/readProgress";
import { whyNotReviewed } from "./whyNotReviewed";

const written: Progress = { state: "written", pages: 2, written: 2, drafts: 0, waiting: 0, questions: 0, handed: false };

it("lets a written document with nothing open be marked", () => {
  expect(whyNotReviewed(written)).toBeNull();
});

it.each<[string, Progress, string]>([
  ["not started", { ...written, state: "none", pages: 0, written: 0 }, "Every page has to be written first."],
  ["made by an earlier version", { ...written, state: "older" }, "Every page has to be written first."],
  ["being written", { ...written, state: "writing", written: 1 }, "Every page has to be written first."],
  ["asked a question", { ...written, questions: 1, drafts: 1 }, "Answer Claude's questions first."],
  ["holding comments not sent", { ...written, drafts: 2, waiting: 1 }, "Send the comments written first."],
  ["with comments sent", { ...written, waiting: 1 }, "Claude is still working on the comments sent."],
])("says why a document %s can't be marked", (_, progress, why) => {
  expect(whyNotReviewed(progress)).toBe(why);
});
