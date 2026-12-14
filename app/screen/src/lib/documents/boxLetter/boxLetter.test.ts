import { expect, it } from "vitest";
import { boxLetter } from "./boxLetter";

it.each([
  [0, "A"],
  [1, "B"],
  [25, "Z"],
  [26, "AA"],
  [51, "AZ"],
])("letters box %i %s, as the CLI does", (index, letter) => {
  expect(boxLetter(index)).toBe(letter);
});
