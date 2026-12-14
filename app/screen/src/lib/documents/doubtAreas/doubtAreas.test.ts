import { expect, it } from "vitest";
import { doubtAreas } from "./doubtAreas";

const doubt = { id: "x", what: "…", areas: [], within: null, options: null, write: null, choices: [], note: null };

it("names no area for a doubt about the whole page", () => {
  expect(doubtAreas(doubt)).toEqual([]);
});

it("names the areas a doubt names and the one it is within, each once, in order", () => {
  expect(doubtAreas({ ...doubt, areas: [3, 1], within: 3 })).toEqual([1, 3]);
  expect(doubtAreas({ ...doubt, within: 2 })).toEqual([2]);
});
