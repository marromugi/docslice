import { expect, it } from "vitest";
import { parseReply, replyBody, targetOf } from "./reply";
import type { Reply } from "./type";

const shapes: [unknown, Reply, string][] = [
  [{ page: 3, id: "flow-2-n331", answer: "2" }, { on: "answer", page: 3, id: "flow-2-n331", answer: "2" }, "p3 doubt flow-2-n331"],
  [{ page: 1, id: "loose", answer: "into", area: 1 }, { on: "answer", page: 1, id: "loose", answer: "into", area: 1 }, "p1 doubt loose"],
  [{ page: 1, id: "kind-2", answer: "kind", kind: "table" }, { on: "answer", page: 1, id: "kind-2", answer: "kind", kind: "table" }, "p1 doubt kind-2"],
  [
    { page: 3, id: "loose", said: "要らない", what: "どこにも入っていない文字" },
    { on: "said", page: 3, id: "loose", said: "要らない", what: "どこにも入っていない文字" },
    "p3 doubt loose",
  ],
  [{ page: 3, id: "loose", said: "要らない" }, { on: "said", page: 3, id: "loose", said: "要らない" }, "p3 doubt loose"],
  [{ page: 3, said: "線の文字を分ける", boxes: [{ at: [0, 0.1, 0.5, 0.25], said: "この線の文字" }, { at: [0, 0, 1, 1], said: "" }] }, { on: "words", page: 3, said: "線の文字を分ける", boxes: [{ at: [0, 0.1, 0.5, 0.25], said: "この線の文字" }, { at: [0, 0, 1, 1], said: "" }] }, "p3 words"],
  [{ page: 2, said: "表にする", boxes: [] }, { on: "words", page: 2, said: "表にする", boxes: [] }, "p2 words"],
  [{ page: 2, said: "", boxes: [{ at: [0, 0, 1, 1], said: "" }] }, { on: "words", page: 2, said: "", boxes: [{ at: [0, 0, 1, 1], said: "" }] }, "p2 words"],
];

it.each(shapes)("reads %j as the reply it is, and writes it back as it was", (body, reply, target) => {
  expect(parseReply(body)).toEqual(reply);
  expect(replyBody(reply)).toEqual(body);
  expect(targetOf(reply)).toBe(target);
});

it("reads a box without a comment as one with nothing written", () => {
  expect(parseReply({ page: 1, said: "x", boxes: [{ at: [0, 0, 1, 1] }] })).toEqual({ on: "words", page: 1, said: "x", boxes: [{ at: [0, 0, 1, 1], said: "" }] });
});

it.each([
  null,
  [],
  { id: "loose", answer: "1" },
  { page: 0, id: "loose", answer: "1" },
  { page: 1, answer: "1" },
  { page: 1, id: "loose" },
  { page: 1, id: "loose", answer: "into", area: 0 },
  { page: 1, id: "loose", answer: "kind", kind: 3 },
  { page: 1, said: "x" },
  { page: 1, boxes: [] },
  { page: 1, said: 1, boxes: [] },
  { page: 1, said: "", boxes: "A" },
  { page: 1, said: "", boxes: [{}] },
  { page: 1, said: "", boxes: [{ at: [0, 0, 1, 1], said: 1 }] },
  { page: 1, said: "", boxes: [{ at: [0, 0, 1.5, 1] }] },
  { page: 1, said: "", boxes: [{ at: [0, 0, 1] }] },
])("refuses %j", (body) => {
  expect(parseReply(body)).toBeUndefined();
});
