import { expect, it } from "vitest";
import { allTakenBack, isAllTakenBack, takenBackWords } from "./allTakenBack";

it("holds no box, and words, which the CLI needs to take it", () => {
  const reply = allTakenBack(3);
  expect(reply).toMatchObject({ page: 3, boxes: [], ordered: false });
  expect(reply.said).not.toBe("");
});

it("knows its own from a person's, the very same words among them", () => {
  expect(isAllTakenBack(allTakenBack(3))).toBe(true);
  expect(isAllTakenBack({ on: "areas", page: 3, boxes: [], said: takenBackWords, ordered: false })).toBe(false);
});
