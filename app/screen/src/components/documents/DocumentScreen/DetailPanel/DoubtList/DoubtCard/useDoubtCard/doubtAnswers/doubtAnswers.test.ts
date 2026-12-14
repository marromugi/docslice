import { expect, it } from "vitest";
import type { Doubt } from "@/lib/documents/readPage";
import { doubtAnswers } from "./doubtAnswers";

const doubt: Doubt = { id: "loose", what: "", areas: [], within: null, options: null, write: null, choices: [], note: null };

const labels = (answers: { label: string }[]) => answers.map((a) => a.label);

it("offers a flow question's options by their number", () => {
  const { buttons, kinds } = doubtAnswers(
    { ...doubt, id: "flow-2-n2", choices: ["accept", "set", "all"], options: [{ says: "いまのまま", value: "name=2" }, { says: "線 B", value: "B=2" }] },
    3,
    [1, 2],
  );
  expect(labels(buttons)).toEqual(["1. いまのまま", "2. 線 B"]);
  expect(buttons[1]?.reply).toEqual({ on: "answer", page: 3, id: "flow-2-n2", answer: "2" });
  expect(kinds).toEqual([]);
});

it("offers each choice, into each of the doubt's areas, and leaves out what it can't offer", () => {
  const { buttons } = doubtAnswers({ ...doubt, id: "overlap-1-2", areas: [1, 2], choices: ["accept", "merge", "into", "set"] }, 1, [1, 2, 3]);
  expect(labels(buttons)).toEqual(["Keep it as it is", "Make the two areas one", "Put it into area 1", "Put it into area 2"]);
  expect(buttons[3]?.reply).toEqual({ on: "answer", page: 1, id: "overlap-1-2", answer: "into", area: 2 });
});

it("offers into every area of the page when the doubt names none", () => {
  const { buttons } = doubtAnswers({ ...doubt, choices: ["accept", "into", "omit"] }, 1, [1, 2]);
  expect(labels(buttons)).toEqual(["Keep it as it is", "Put it into area 1", "Put it into area 2", "Leave it out of the document"]);
});

it("offers every kind of area for kind", () => {
  const { buttons, kinds } = doubtAnswers({ ...doubt, id: "kind-2", choices: ["accept", "kind", "omit"] }, 1, []);
  expect(labels(buttons)).toEqual(["Keep it as it is", "Leave it out of the document"]);
  expect(labels(kinds)).toEqual(["title", "text", "table", "form", "figure", "flow", "image", "note", "other"]);
  expect(kinds[2]?.reply).toEqual({ on: "answer", page: 1, id: "kind-2", answer: "kind", kind: "table" });
});
