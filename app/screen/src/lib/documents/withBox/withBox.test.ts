import { expect, it } from "vitest";
import type { DrawnBox } from "@/lib/documents/reply";
import { withBox } from "./withBox";

const a: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "線が抜けている" };
const b: DrawnBox = { kind: "?", at: [0.5, 0.5, 0.1, 0.1], said: "", as: "on", to: "A" };
const reply = { on: "areas" as const, page: 2, boxes: [a, b], said: "全体", ordered: true };

it("puts the box in place of the one at index, keeping the others and the page's note", () => {
  const moved: DrawnBox = { ...b, at: [0.6, 0.5, 0.2, 0.1] };
  expect(withBox(reply, 1, moved)).toEqual({ ...reply, boxes: [a, moved] });
});

it("stops on an index the reply has no box at", () => {
  expect(() => withBox(reply, 2, a)).toThrow("the areas reply of page 2 has no box 2");
  expect(() => withBox(reply, -1, a)).toThrow();
});
