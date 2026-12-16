import { expect, it } from "vitest";
import { parseProgress } from "./readProgress";

const body = { state: "writing", pages: 10, written: 3, drafts: 1, waiting: 0, questions: 2 };

it("reads what the app sends", () => {
  expect(parseProgress(body)).toEqual(body);
});

it.each([null, {}, { ...body, state: "running" }, { ...body, written: -1 }, { ...body, questions: "2" }])("refuses %j", (value) => {
  expect(parseProgress(value)).toBeUndefined();
});
