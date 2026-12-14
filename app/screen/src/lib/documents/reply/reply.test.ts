import { expect, it } from "vitest";
import { parseReply, replyBody } from "./reply";
import type { Reply } from "./type";

const shapes: [unknown, Reply][] = [
  [{ page: 3, id: "flow-2-n331", answer: "2" }, { on: "answer", page: 3, id: "flow-2-n331", answer: "2" }],
  [{ page: 1, id: "loose", answer: "into", area: 1 }, { on: "answer", page: 1, id: "loose", answer: "into", area: 1 }],
  [{ page: 1, id: "kind-2", answer: "kind", kind: "table" }, { on: "answer", page: 1, id: "kind-2", answer: "kind", kind: "table" }],
  [{ page: 3, id: "loose", said: "要らない" }, { on: "said", page: 3, id: "loose", said: "要らない" }],
  [{ page: 3, flow: 2, said: "線が抜けている" }, { on: "flow", page: 3, flow: 2, said: "線が抜けている" }],
  [
    { page: 3, boxes: [{ kind: "flow", at: [0, 0.1, 0.5, 0.25], said: "x", as: "on", to: "B" }, { kind: "?", at: [0, 0, 1, 1], said: "" }], said: "y", ordered: true },
    {
      on: "areas",
      page: 3,
      boxes: [
        { kind: "flow", at: [0, 0.1, 0.5, 0.25], said: "x", as: "on", to: "B" },
        { kind: "?", at: [0, 0, 1, 1], said: "" },
      ],
      said: "y",
      ordered: true,
    },
  ],
  [{ page: 2, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "z" }] }, { on: "areas", page: 2, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "z" }], said: "", ordered: false }],
];

it.each(shapes)("reads %j as the reply it is, and writes it back as it was", (body, reply) => {
  expect(parseReply(body)).toEqual(reply);
  expect(replyBody(reply)).toEqual(body);
});

it("leaves out what an areas reply says of nothing: an empty said, ordered false", () => {
  expect(replyBody({ on: "areas", page: 1, boxes: [], said: "", ordered: false })).toEqual({ page: 1, boxes: [] });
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
  { page: 1, flow: 2 },
  { page: 1, flow: "2", said: "x" },
  { page: 1, boxes: "A" },
  { page: 1, boxes: [{ kind: "text", at: [0, 0, 1.5, 1], said: "" }] },
  { page: 1, boxes: [{ kind: "text", at: [0, 0, 1], said: "" }] },
  { page: 1, boxes: [{ at: [0, 0, 1, 1], said: "" }] },
  { page: 1, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "", as: "on" }] },
  { page: 1, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "", as: "under", to: "B" }] },
  { page: 1, boxes: [], ordered: "yes" },
])("refuses %j", (body) => {
  expect(parseReply(body)).toBeUndefined();
});
