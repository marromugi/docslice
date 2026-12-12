import { expect, it } from "vitest";
import { answerLabel } from "./answerLabel";

it.each([
  [{ answer: "3" }, "Option 3"],
  [{ answer: "accept" }, "Keep it as it is"],
  [{ answer: "merge" }, "Make the two areas one"],
  [{ answer: "drop" }, "This area isn't needed"],
  [{ answer: "omit" }, "Leave it out of the document"],
  [{ answer: "into", area: 2 }, "Put it into area 2"],
  [{ answer: "kind", kind: "table" }, "Make the area's kind table"],
  [{ answer: "B=2 C=1" }, "B=2 C=1"],
  [{ answer: "03" }, "03"],
])("says %j as %s", (answer, said) => {
  expect(answerLabel(answer)).toBe(said);
});
