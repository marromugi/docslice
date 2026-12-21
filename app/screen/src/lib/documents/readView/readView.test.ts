import { expect, it } from "vitest";
import { parseView } from "./readView";

const spot = { page: 1, x: 0.1, y: 0.1, w: 0.5, h: 0.5 };
const comment = { id: 1, from: 3, to: 3, what: "", quote: "申込書", nth: 0, said: "日付も", marks: ["p1s1"], sent: true, reply: 0, ask: 0, result: "asked", answer: "どの日付?", after: 1 };
const question = { id: 1, from: 0, to: 0, marks: [], text: "いつ?", options: ["今年"] };
const view = { written: true, mark: "ab", body: "# 受付\n", notes: [{ line: 5, text: "窓口へ" }], spots: [[spot], []], places: { p1s1: spot }, comments: [comment], questions: [question] };

it("reads what the app sends", () => {
  expect(parseView({ view })).toEqual({ ...view, places: new Map([["p1s1", spot]]) });
  const unwritten = { ...view, written: false, mark: "", body: "", notes: [], spots: [], places: {} };
  expect(parseView({ view: unwritten })).toEqual({ ...unwritten, places: new Map() });
});

it.each([{}, { view: null }, { view: { ...view, written: undefined } }, { view: { ...view, mark: 3 } }, { view: { ...view, body: 3 } }, { view: { ...view, places: null } }, { view: { ...view, comments: [{ ...comment, result: "maybe" }] } }, { view: { ...view, spots: [null] } }, { view: { ...view, places: { p1s1: 3 } } }])("refuses %j", (body) => {
  expect(parseView(body)).toBeUndefined();
});
