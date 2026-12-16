// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { FileIcon } from "@/components/ui/FileIcon";
import type { FileIconProps } from "@/components/ui/FileIcon";
import type { FileKind } from "@/lib/documents/fileKind";
import { FileKindIcon } from "./FileKindIcon";

afterEach(cleanup);

it.each<[FileKind, string, FileIconProps["shape"]]>([
  ["xlsx", "Spreadsheet (.xlsx)", "sheet"],
  ["pptx", "Slides (.pptx)", "slide"],
  ["docx", "Text document (.docx)", "text"],
  ["other", "Other file", "page"],
])("names the %s picture %s and draws it as a %s", (kind, name, shape) => {
  render(
    <>
      <FileKindIcon kind={kind} />
      <FileIcon shape={shape} aria-label="expected" />
    </>,
  );
  const icon = screen.getByRole("img", { name });
  const expected = screen.getByRole("img", { name: "expected" });
  expect(icon.innerHTML).toBe(expected.innerHTML);
  expect(icon.getAttribute("class")).toBe(expected.getAttribute("class"));
});
