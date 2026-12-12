// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { MarkdownPreview } from "./MarkdownPreview";

afterEach(cleanup);

it("renders headings and tables", () => {
  render(<MarkdownPreview markdown={"# 業務フロー\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"} />);
  expect(screen.getByRole("heading", { name: "業務フロー" })).toBeDefined();
  expect(screen.getByRole("table")).toBeDefined();
});

it("leaves out HTML written in the Markdown", () => {
  const { container } = render(<MarkdownPreview markdown={'before\n\n<img src="https://example.com/x.png"><script>alert(1)</script>\n\n<!-- note -->\n\nafter'} />);
  expect(container.querySelector("img")).toBeNull();
  expect(container.querySelector("script")).toBeNull();
  expect(container.textContent).not.toContain("note");
  expect(screen.getByText("after")).toBeDefined();
});

it("shows a picture's name instead of loading it, from here or elsewhere", () => {
  const { container } = render(<MarkdownPreview markdown={"![業務フロー](area_2.png)\n\n![](https://example.com/x.png)"} />);
  expect(container.querySelector("img")).toBeNull();
  expect(screen.getByText(/Picture area_2.png: 業務フロー/)).toBeDefined();
  expect(screen.getByText(/Picture https:\/\/example.com\/x.png/)).toBeDefined();
});
