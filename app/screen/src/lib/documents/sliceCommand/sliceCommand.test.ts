import { expect, it } from "vitest";
import { sliceCommand } from "./sliceCommand";

it("writes paths that need no quoting as they are", () => {
  expect(sliceCommand("/d/doc-1/book.xlsx", "/d/doc-1/work")).toBe("/docslice:slice /d/doc-1/book.xlsx /d/doc-1/work");
});

it.each([
  ["a space", "/Users/me/Library/Application Support/docslice/documents/doc-1/book.xlsx", "'/Users/me/Library/Application Support/docslice/documents/doc-1/book.xlsx'"],
  ["letters past ASCII", "/d/doc-1/売上 表.xlsx", "'/d/doc-1/売上 表.xlsx'"],
  ["a single quote", "/d/doc-1/it's.xlsx", `'/d/doc-1/it'\\''s.xlsx'`],
  ["a dollar sign", "/d/doc-1/$HOME.xlsx", "'/d/doc-1/$HOME.xlsx'"],
])("quotes a path with %s, as a shell would read it back", (_, path, quoted) => {
  expect(sliceCommand(path, "/d/doc-1/work")).toBe(`/docslice:slice ${quoted} /d/doc-1/work`);
});
