// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { FileKindIcon } from "./FileKindIcon";

afterEach(cleanup);

it("names each kind's picture and draws each with its own shape and color", () => {
  render(
    <>
      <FileKindIcon kind="xlsx" />
      <FileKindIcon kind="pptx" />
      <FileKindIcon kind="other" />
    </>,
  );
  const icons = ["Spreadsheet (.xlsx)", "Slides (.pptx)", "Other file"].map((name) => screen.getByRole("img", { name }));
  expect(new Set(icons.map((icon) => icon.innerHTML)).size).toBe(3);
  expect(new Set(icons.map((icon) => icon.getAttribute("class"))).size).toBe(3);
});
