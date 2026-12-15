import { expect, it } from "vitest";
import { allTakenBack, takenBackWords } from "@/lib/documents/allTakenBack";
import { parseReply, replyBody, targetOf } from "./reply";
import type { DrawnBox, Reply } from "./type";

const shapes: [unknown, Reply, string][] = [
  [{ page: 3, id: "flow-2-n331", answer: "2" }, { on: "answer", page: 3, id: "flow-2-n331", answer: "2" }, "p3 doubt flow-2-n331"],
  [{ page: 1, id: "loose", answer: "into", area: 1 }, { on: "answer", page: 1, id: "loose", answer: "into", area: 1 }, "p1 doubt loose"],
  [{ page: 1, id: "kind-2", answer: "kind", kind: "table" }, { on: "answer", page: 1, id: "kind-2", answer: "kind", kind: "table" }, "p1 doubt kind-2"],
  [{ page: 3, id: "loose", said: "要らない" }, { on: "said", page: 3, id: "loose", said: "要らない" }, "p3 doubt loose"],
  [{ page: 3, flow: 2, said: "線が抜けている" }, { on: "flow", page: 3, flow: 2, said: "線が抜けている" }, "p3 flow 2"],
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
    "p3 areas",
  ],
  [{ page: 2, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "z" }] }, { on: "areas", page: 2, boxes: [{ kind: "text", at: [0, 0, 1, 1], said: "z" }], said: "", ordered: false }, "p2 areas"],
  [
    { page: 2, boxes: [{ kind: "figure", at: [0, 0, 1, 1], said: "", reshape: "行が月、列が店", as: "on", to: 1, toArea: { kind: "text", box: [0, 0, 1, 1] } }] },
    { on: "areas", page: 2, boxes: [{ kind: "figure", at: [0, 0, 1, 1], said: "", reshape: "行が月、列が店", as: "on", to: 1, toArea: { kind: "text", box: [0, 0, 1, 1] } }], said: "", ordered: false },
    "p2 areas",
  ],
];

it.each(shapes)("reads %j as the reply it is, and writes it back as it was", (body, reply, target) => {
  expect(parseReply(body)).toEqual(reply);
  expect(replyBody(reply)).toEqual(body);
  expect(targetOf(reply)).toBe(target);
});

it("leaves out what an areas reply says of nothing: an empty said, ordered false", () => {
  const box: DrawnBox = { kind: "text", at: [0, 0, 1, 1], said: "" };
  expect(replyBody({ on: "areas", page: 1, boxes: [box], said: "", ordered: false })).toEqual({ page: 1, boxes: [box] });
});

it("reads a box that asks no layout without one, and no box whose layout isn't words", () => {
  const box = { kind: "text", at: [0, 0, 1, 1], said: "" };
  expect(parseReply({ page: 1, boxes: [{ ...box, reshape: "" }] })).toEqual({ on: "areas", page: 1, boxes: [box], said: "", ordered: false });
  expect(parseReply({ page: 1, boxes: [{ ...box, reshape: "表にする" }] })).toEqual({ on: "areas", page: 1, boxes: [{ ...box, reshape: "表にする" }], said: "", ordered: false });
  expect(parseReply({ page: 1, boxes: [{ ...box, reshape: 1 }] })).toBeUndefined();
});

it("keeps whether the words on a page without a box are a person's, whatever they are, and tells one kept before it did by its words", () => {
  const own = allTakenBack(2);
  const person = { on: "areas", page: 2, boxes: [], said: takenBackWords, ordered: false } satisfies Reply;
  expect(replyBody(own)).toEqual({ page: 2, boxes: [], said: takenBackWords, takenBack: true });
  expect(replyBody(person)).toEqual({ page: 2, boxes: [], said: takenBackWords, takenBack: false });
  for (const reply of [own, person]) expect(parseReply(replyBody(reply))).toEqual(reply);
  expect(parseReply({ page: 2, boxes: [], said: takenBackWords })).toEqual(own);
  expect(parseReply({ page: 2, boxes: [], said: "x" })).toEqual({ ...person, said: "x" });
  // With a box the words are a person's: the screen's own go with none.
  const box = { kind: "text", at: [0, 0, 1, 1], said: "" };
  expect(parseReply({ page: 2, boxes: [box], said: takenBackWords })).toEqual({ ...person, boxes: [box] });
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
  { page: 1, boxes: [], said: "x", takenBack: "yes" },
])("refuses %j", (body) => {
  expect(parseReply(body)).toBeUndefined();
});
