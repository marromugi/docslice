import { expect, it } from "vitest";
import type { Comment } from "@/lib/documents/readView";
import { conversationsOf } from "./conversations";

const comment: Comment = { id: 1, from: 0, to: 0, what: "", quote: "", nth: 0, said: "a", marks: [], sent: true, reply: 0, ask: 0, result: "", answer: "", after: 0 };

/** Each conversation's turns by their comment's number, with a after it for an answer. */
function heard(comments: Comment[]): string[] {
  return conversationsOf(comments).map(({ turns }) => turns.map((t) => `${String(t.comment.id)}${t.answer ? "a" : ""}`).join(" "));
}

it("puts a reply to a reply in the thread of the first comment", () => {
  const all: Comment[] = [
    { ...comment, result: "done", after: 1 },
    { ...comment, id: 2 },
    { ...comment, id: 3, reply: 1, result: "kept", after: 3 },
    { ...comment, id: 4, reply: 3, sent: false },
    { ...comment, id: 5, sent: false },
  ];
  expect(heard(all)).toEqual(["1 1a 3 3a 4", "2"]);
  expect(conversationsOf(all)[0]).toMatchObject({ first: { id: 1 }, last: { id: 3 }, draft: { id: 4 }, open: [] });
});

it("puts an answer after the reply that was sent before it, which does not answer what it asks", () => {
  const all: Comment[] = [
    { ...comment, result: "asked", after: 2 },
    { ...comment, id: 2, reply: 1, result: "done", after: 2 },
  ];
  expect(heard(all)).toEqual(["1 2 1a 2a"]);
  expect(conversationsOf(all)[0]?.open.map((c) => c.id)).toEqual([1]);
  const draft: Comment = { ...comment, id: 3, reply: 1, sent: false };
  expect(conversationsOf([...all, draft])[0]?.open).toHaveLength(1);
  expect(conversationsOf([...all, { ...draft, sent: true }])[0]?.open).toEqual([]);
});

it("reads answers kept without their order as given at once", () => {
  expect(heard([{ ...comment, result: "asked" }, { ...comment, id: 2, reply: 1 }])).toEqual(["1 1a 2"]);
});
