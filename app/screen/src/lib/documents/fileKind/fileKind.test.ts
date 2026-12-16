import { expect, it } from "vitest";
import { fileKind } from "./fileKind";

it.each([
  ["/d/doc-1/book.xlsx", "xlsx"],
  ["/d/doc-1/deck.pptx", "pptx"],
  ["/d/doc-1/BOOK.XLSX", "xlsx"],
  ["/d/doc-1/Deck.PptX", "pptx"],
  ["/d/doc-1/売上 2026.1.xlsx", "xlsx"],
  ["/d/doc-1/notes.docx", "docx"],
  ["/d/doc-1/notes.doc", "other"],
  ["/d/doc-1/book.xlsx.bak", "other"],
  ["/d/doc-1/xlsx", "other"],
  ["/d/doc.xlsx/book", "other"],
])("reads %s as %s", (file, kind) => {
  expect(fileKind({ file, name: "ignored.pptx" })).toBe(kind);
});

it("goes by the file, not the name, when the app holds a copy", () => {
  expect(fileKind({ file: "/d/doc-1/deck.pptx", name: "book.xlsx" })).toBe("pptx");
});

it.each([
  ["book.xlsx", "xlsx"],
  ["deck.pptx", "pptx"],
  ["notes.txt", "other"],
  ["", "other"],
])("reads the name %s as %s when the app holds no copy of the file", (name, kind) => {
  expect(fileKind({ file: "", name })).toBe(kind);
});
