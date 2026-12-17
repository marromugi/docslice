import { expect, it } from "vitest";
import type { Comment } from "@/lib/documents/readView";
import { threadsOf } from "./threadsOf";

const place = { from: 3, to: 3, what: "", quote: "申込書", nth: 0 };
const comment: Comment = { ...place, id: 1, said: "a", marks: [], sent: false, reply: 0, ask: 0, result: "", answer: "", after: 0 };

it("puts what is said of one place together, in the order the places came up", () => {
  const other = { ...comment, id: 2, quote: "", what: "table" };
  const again = { ...comment, id: 3 };
  expect(threadsOf([comment, other, again], null).map((t) => t.comments.map((c) => c.id))).toEqual([[1, 3], [2]]);
});

it("adds the place a comment is begun on, unless something is said of it already", () => {
  expect(threadsOf([], place)).toMatchObject([{ place, comments: [] }]);
  expect(threadsOf([comment], place)).toHaveLength(1);
});
