import { expect, it } from "vitest";
import { parseReply } from "./reply";

const at = [0, 0, 1, 1];
const line = { from: 3, to: 4, text: "a\nb", said: "見出しにする" };

it.each([
  { page: 3, said: "線の文字を分ける", lines: [line], boxes: [{ at: [0, 0.1, 0.5, 0.25], said: "この線の文字" }, { at, said: "" }] },
  { page: 2, said: "表にする", lines: [], boxes: [] },
  { page: 2, said: "", lines: [], boxes: [{ at, said: "" }] },
])("reads %j as it is", (body) => {
  expect(parseReply(body)).toEqual(body);
});

it("reads a box without a comment as one with nothing written, and no lines as none", () => {
  expect(parseReply({ page: 1, said: "x", boxes: [{ at }] })).toEqual({ page: 1, said: "x", lines: [], boxes: [{ at, said: "" }] });
});

it.each([
  null,
  [],
  { said: "x", boxes: [] },
  { page: 0, said: "x", boxes: [] },
  { page: 1, id: "loose", answer: "1" },
  { page: 1, said: "x" },
  { page: 1, boxes: [] },
  { page: 1, said: 1, boxes: [] },
  { page: 1, said: "", boxes: "A" },
  { page: 1, said: "", boxes: [{}] },
  { page: 1, said: "", boxes: [{ at, said: 1 }] },
  { page: 1, said: "", boxes: [{ at: [0, 0, 1.5, 1] }] },
  { page: 1, said: "", boxes: [{ at: [0, 0, 1] }] },
  { page: 1, said: "", boxes: [], lines: "3" },
  { page: 1, said: "", boxes: [], lines: [{ ...line, from: 0 }] },
  { page: 1, said: "", boxes: [], lines: [{ ...line, to: 2 }] },
  { page: 1, said: "", boxes: [], lines: [{ ...line, text: null }] },
  { page: 1, said: "", boxes: [], lines: [{ from: 1, to: 1, text: "a" }] },
])("refuses %j", (body) => {
  expect(parseReply(body)).toBeUndefined();
});
