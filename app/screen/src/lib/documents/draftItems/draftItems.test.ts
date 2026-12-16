import { expect, it } from "vitest";
import type { Reply } from "@/lib/documents/reply";
import { draftItems } from "./draftItems";

const kept = (id: number, reply: Reply) => ({ id, target: "", reply, updatedAt: "2026-12-12T00:00:00Z" });

it("lists one item per answer, note beside a doubt, and page with words or boxes", () => {
  const at: [number, number, number, number] = [0, 0, 1, 1];
  const replies = [
    kept(1, { on: "answer", page: 2, id: "flow-2-n2", answer: "3" }),
    kept(2, { on: "said", page: 1, id: "charts", said: "グラフは要らない" }),
    kept(3, { on: "words", page: 1, said: "表にする", boxes: [] }),
    kept(4, { on: "words", page: 2, said: "A と B は別", boxes: [{ at, said: "" }, { at, said: "見出し" }] }),
    kept(5, { on: "words", page: 3, said: "", boxes: [{ at, said: "" }] }),
  ];
  expect(draftItems(replies)).toEqual([
    { id: 1, where: "p2 · doubt flow-2-n2", text: "Option 3" },
    { id: 2, where: "p1 · doubt charts", text: "グラフは要らない" },
    { id: 3, where: "p1", text: "表にする" },
    { id: 4, where: "p2 · boxes A, B", text: "A と B は別\nB: 見出し" },
    { id: 5, where: "p3 · box A", text: "No words yet: write what to improve over the page." },
  ]);
});
