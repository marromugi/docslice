import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { withDrawnBox } from "./withDrawnBox";

const note: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
const drawn: DrawnBox = { kind: "omit", at: [0.9, 0.95, 0.1, 0.05], said: "" };

it("starts the page's areas reply with the box", () => {
  expect(withDrawnBox(undefined, 3, drawn)).toEqual({ on: "areas", page: 3, boxes: [drawn], said: "", ordered: false });
});

it("puts the box after the others, even one at the same place", () => {
  const reply = { on: "areas" as const, page: 3, boxes: [note], said: "全体", ordered: false };
  expect(withDrawnBox(reply, 3, drawn)).toEqual({ ...reply, boxes: [note, drawn] });
  expect(withDrawnBox(reply, 3, note).boxes).toEqual([note, note]);
});
