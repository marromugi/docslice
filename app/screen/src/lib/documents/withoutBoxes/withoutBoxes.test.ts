import { expect, it } from "vitest";
import type { AreasReply, DrawnBox } from "@/lib/documents/reply";
import { withoutBoxes } from "./withoutBoxes";

const a: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "a" };
const reply: AreasReply = { on: "areas", page: 2, boxes: [a, a], said: "words", ordered: true };

it("leaves the words of the page alone, with no order of boxes", () => {
  expect(withoutBoxes(reply)).toEqual({ on: "areas", page: 2, boxes: [], said: "words", ordered: false });
});

it("leaves nothing when nothing is written of the page", () => {
  expect(withoutBoxes({ ...reply, said: "" })).toBeUndefined();
});
