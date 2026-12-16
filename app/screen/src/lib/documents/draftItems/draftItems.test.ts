import { expect, it } from "vitest";
import type { Reply } from "@/lib/documents/reply";
import { draftItems } from "./draftItems";

const kept = (id: number, reply: Reply) => ({ id, target: "", reply, updatedAt: "2026-12-12T00:00:00Z" });

it("lists one item per page with words, comments on lines or boxes", () => {
  const at: [number, number, number, number] = [0, 0, 1, 1];
  const replies = [
    kept(3, { page: 1, said: "表にする", lines: [], boxes: [] }),
    kept(4, { page: 2, said: "A と B は別", lines: [{ from: 3, to: 4, text: "\n手順", said: "番号をつける" }], boxes: [{ at, said: "" }, { at, said: "見出し" }] }),
    kept(5, { page: 3, said: "", lines: [], boxes: [{ at, said: "" }] }),
    kept(6, { page: 4, said: "", lines: [{ from: 2, to: 2, text: "あ".repeat(41), said: "短く" }], boxes: [] }),
  ];
  expect(draftItems(replies)).toEqual([
    { id: 3, where: "p1", text: "表にする" },
    { id: 4, where: "p2 · boxes A, B", text: "A と B は別\nlines 3–4 “手順”: 番号をつける\nB: 見出し" },
    { id: 5, where: "p3 · box A", text: "No words yet: write what to improve over the page." },
    { id: 6, where: "p4", text: `line 2 “${"あ".repeat(40)}…”: 短く` },
  ]);
});
