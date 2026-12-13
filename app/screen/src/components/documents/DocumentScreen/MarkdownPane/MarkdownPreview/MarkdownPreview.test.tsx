// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MarkdownPreview } from "./MarkdownPreview";

vi.mock("./CodeBlock/MermaidDiagram/useMermaidDiagram/drawMermaid", () => ({ drawMermaid: () => new Promise(() => undefined) }));

afterEach(cleanup);

it("renders headings and tables", () => {
  render(<MarkdownPreview markdown={"# 業務フロー\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"} />);
  expect(screen.getByRole("heading", { name: "業務フロー" })).toBeDefined();
  expect(screen.getByRole("table")).toBeDefined();
});

it("keeps a footnote, a link within the page and a link to a file beside page.md as text, so none leaves the screen", () => {
  const { container } = render(<MarkdownPreview markdown={"a[^1] [inside](#x) [file](notes.md) [web](https://example.com/) [mail](mailto:a@b.c)\n\n[^1]: Yes\n"} />);
  expect([...container.querySelectorAll("a")].map((a) => [a.textContent, a.getAttribute("href"), a.getAttribute("target")])).toEqual([
    ["web", "https://example.com/", "_blank"],
    ["mail", "mailto:a@b.c", "_blank"],
  ]);
  expect(screen.getByText("inside")).toBeDefined();
  expect(screen.getByText("file")).toBeDefined();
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

it("draws a mermaid code block as a diagram instead of showing its code", () => {
  const { container } = render(<MarkdownPreview markdown={"```mermaid\nflowchart TD\n  a --> b\n```\n"} />);
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
  expect(container.querySelector("pre")).toBeNull();
});
