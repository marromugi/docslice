import { expect, it } from "vitest";
import { parseProgress } from "./readProgress";

const body = { state: "writing", pages: 10, written: 3, drafts: 1, waiting: 0, questions: 2, handed: false };

it("reads what the app sends", () => {
  expect(parseProgress(body)).toEqual(body);
});

it.each([null, {}, { ...body, state: "running" }, { ...body, written: -1 }, { ...body, questions: "2" }, { ...body, handed: "no" }, { state: "none", pages: 0, written: 0, drafts: 0, waiting: 0, questions: 0 }])("refuses %j", (value) => {
  expect(parseProgress(value)).toBeUndefined();
});
