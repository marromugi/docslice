import { expect, it } from "vitest";
import { allTakenBack } from "@/lib/documents/allTakenBack";
import type { AreasReply, DrawnBox } from "@/lib/documents/reply";
import { withPageWords } from "./withPageWords";

const a: DrawnBox = { kind: "flow", at: [0, 0, 1, 1], said: "a" };
const current: AreasReply = { on: "areas", page: 2, boxes: [a, a], said: "old", ordered: true };

it("writes words on a page that holds nothing, and changes only the words of one that does", () => {
  expect(withPageWords(undefined, 2, "new")).toEqual({ on: "areas", page: 2, boxes: [], said: "new", ordered: false });
  expect(withPageWords(current, 2, "new")).toEqual({ ...current, said: "new" });
});

it("makes a person's reply of the screen's own", () => {
  expect(withPageWords(allTakenBack(2), 2, "new")).toEqual({ on: "areas", page: 2, boxes: [], said: "new", ordered: false });
});
