import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { allTakenBack, isAllTakenBack } from "./allTakenBack";

const box: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "" };

it("holds no box, and words, which the CLI needs to take it", () => {
  const reply = allTakenBack(3);
  expect(reply).toMatchObject({ page: 3, boxes: [], ordered: false });
  expect(reply.said).not.toBe("");
});

it("knows its own from what a person wrote of a page, and from one with a box", () => {
  const reply = allTakenBack(3);
  expect(isAllTakenBack(reply)).toBe(true);
  expect(isAllTakenBack({ ...reply, said: "全体" })).toBe(false);
  expect(isAllTakenBack({ ...reply, boxes: [box] })).toBe(false);
});
