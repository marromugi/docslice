import { expect, it } from "vitest";
import type { PageBox } from "@/lib/documents/pageBoxes";
import { boxesCounted } from "./boxesCounted";

const area = { n: 1, kind: "text", label: "", box: null, pageMdLines: null, flow: false, omitted: false };
const boxes = (drawn: number, notes: number): PageBox[] =>
  Array.from({ length: drawn + notes }, (_, index) => ({ index, letter: "A", box: { kind: "text", at: [0, 0, 1, 1], said: "" }, area: index < drawn ? null : area, linkedTo: undefined }));

it.each([
  [1, 0, "1 box"],
  [2, 0, "2 boxes"],
  [0, 1, "1 note"],
  [1, 2, "1 box and 2 notes"],
])("counts %i drawn and %i on areas as %s", (drawn, notes, words) => {
  expect(boxesCounted(boxes(drawn, notes))).toBe(words);
});
