import { expect, it } from "vitest";
import type { Document } from "@/lib/documents/parseDocument";
import { groupByFolder } from "./groupByFolder";

const doc = (id: number, folder: string): Document => ({ id, name: `${String(id)}.xlsx`, file: "", work: "/w", folder, kept: true, reviewed: false, handed: false, createdAt: new Date(0) });

it("puts the named folders in name order, then the documents in none, each in the order given", () => {
  const groups = groupByFolder([doc(6, ""), doc(5, "b"), doc(4, "a"), doc(3, ""), doc(2, "b"), doc(1, "B")]);
  expect(groups.map((g) => [g.folder, g.documents.map((d) => d.id)])).toEqual([
    ["a", [4]],
    ["b", [5, 2]],
    ["B", [1]],
    ["", [6, 3]],
  ]);
});

it("gives one group of none when nothing is filed, and none for no documents", () => {
  expect(groupByFolder([doc(2, ""), doc(1, "")]).map((g) => [g.folder, g.documents.length])).toEqual([["", 2]]);
  expect(groupByFolder([])).toEqual([]);
});

it("leaves out the group of none when every document is filed", () => {
  expect(groupByFolder([doc(1, "x")]).map((g) => g.folder)).toEqual(["x"]);
});
