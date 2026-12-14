// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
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

it("draws a table written as HTML, with its merged cells and line breaks", () => {
  const { container } = render(<MarkdownPreview markdown={'<table>\n<tr><td colspan="2">見出し\n<tr><td>a<br>b<td>c\n</table>\n'} />);
  expect(screen.getByRole("table")).toBeDefined();
  expect([...container.querySelectorAll("td")].map((td) => [td.textContent.trim(), td.getAttribute("colspan")])).toEqual([
    ["見出し", "2"],
    ["ab", null],
    ["c", null],
  ]);
  expect(container.querySelector("td br")).not.toBeNull();
});

it("strips a script and a comment written in the Markdown, and loads no picture it names", () => {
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

it("shows a picture beside page.md from the page's folder, and one elsewhere or one that fails by its name", () => {
  const files = (name: string) => `api/documents/7/pages/2/files/${name}`;
  const { container } = render(
    <MarkdownPreview files={files} markdown={"![業務フロー](area_2.png)\n\n![](https://example.com/x.png)\n\n![](../p1/page.png)\n\n![gone](area_3.png)"} />,
  );
  const shown = [...container.querySelectorAll("img")];
  expect(shown.map((img) => [img.getAttribute("src"), img.getAttribute("alt")])).toEqual([
    ["api/documents/7/pages/2/files/area_2.png", "業務フロー"],
    ["api/documents/7/pages/2/files/area_3.png", "gone"],
  ]);
  expect(screen.getByText(/Picture https:\/\/example.com\/x.png/)).toBeDefined();
  expect(screen.getByText(/Picture \.\.\/p1\/page.png/)).toBeDefined();
  fireEvent.error(screen.getByAltText("gone"));
  expect(container.querySelectorAll("img")).toHaveLength(1);
  expect(screen.getByText(/Picture area_3.png: gone/)).toBeDefined();
});

it("draws a mermaid code block as a diagram instead of showing its code", () => {
  const { container } = render(<MarkdownPreview markdown={"```mermaid\nflowchart TD\n  a --> b\n```\n"} />);
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
  expect(container.querySelector("pre")).toBeNull();
});
