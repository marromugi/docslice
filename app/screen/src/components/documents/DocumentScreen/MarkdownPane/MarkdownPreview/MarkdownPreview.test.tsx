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

it("without the page's files, shows every picture by its name instead of loading it", () => {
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

it("leaves out HTML the CLI does not write, so text naming a tag changes nothing around it", () => {
  const { container } = render(
    <MarkdownPreview
      markdown={"<table><tr><td> の順に書く\n\n## 次の節\n\n記号 <plaintext> の説明\n\n## 最後\n\n| 欄 | 説明 |\n|---|---|\n| <input> | 入力<br>欄 |\n| <td> | セル |\n"}
    />,
  );
  expect(screen.getByRole("heading", { name: "次の節" })).toBeDefined();
  expect(screen.getByRole("heading", { name: "最後" })).toBeDefined();
  expect(container.querySelector("input")).toBeNull();
  expect([...container.querySelectorAll("tr")].map((tr) => tr.children.length)).toEqual([2, 2, 2]);
  expect(container.querySelector("td br")).not.toBeNull();
});

it("strips what could run or leave its place from a table written as HTML", () => {
  const { container } = render(
    <MarkdownPreview markdown={'<table><tr><td style="position:fixed" onclick="alert(1)">a<script>alert(1)</script><iframe src="/"></iframe><form action="/"></form></td></tr></table>'} />,
  );
  expect(container.querySelector("script, iframe, form")).toBeNull();
  expect(container.querySelector("td")?.getAttributeNames()).toEqual([]);
});

it.each(['<table align="left">\n<tr><td>a<br/>b\n</table>', "<TABLE>\n<tr><td>a<BR />b\n</TABLE>", "  <table>\n<tr><td>a<br>b\n</table>"])("draws a table however its tags are spelled: %s", (markdown) => {
  const { container } = render(<MarkdownPreview markdown={markdown} />);
  expect(container.querySelector("table td br")).not.toBeNull();
});

it.each(["a<br/>b", "a<br />b", "a<BR>b"])("draws a line break however it is spelled: %s", (markdown) => {
  const { container } = render(<MarkdownPreview markdown={markdown} />);
  expect(container.querySelector("p br")).not.toBeNull();
});

it.each(["<div><table><tr><td>a</table>", "<table><tr><td>a</table><div>", "<div><br>", "<br>\n<div>"])("leaves out a table or a line break with other HTML around it: %s", (markdown) => {
  const { container } = render(<MarkdownPreview markdown={`${markdown}\n\n## after`} />);
  expect(container.querySelector("table")).toBeNull();
  expect(screen.getByRole("heading", { name: "after" }).closest("div div div")).toBeNull();
});

it("leaves out a block whose tag only starts like a table's", () => {
  const { container } = render(<MarkdownPreview markdown={"<tablex>\n中身</table>\n\n本文"} />);
  expect(container.textContent).not.toContain("中身");
});

it("shows another picture in the place of one that failed", () => {
  const files = (name: string) => `files/${name}`;
  const { rerender } = render(<MarkdownPreview files={files} markdown="![one](area_1.png)" />);
  fireEvent.error(screen.getByAltText("one"));
  rerender(<MarkdownPreview files={files} markdown="![two](area_2.png)" />);
  expect(screen.getByAltText("two").getAttribute("src")).toBe("files/area_2.png");
});

it("draws raised and lowered text in a paragraph, a heading and a Markdown table", () => {
  const { container } = render(
    <MarkdownPreview markdown={"# 10<sup>6</sup>\n\nm<sup>2</sup> と H<sub>2</sub>O\n\n| a | b |\n|---|---|\n| m<sup>2</sup> | H<sub>2</sub>O |\n"} />,
  );
  expect(container.querySelector("h1")?.innerHTML).toBe("10<sup>6</sup>");
  expect(container.querySelector("p")?.innerHTML).toBe("m<sup>2</sup> と H<sub>2</sub>O");
  expect([...container.querySelectorAll("td")].map((td) => td.innerHTML)).toEqual(["m<sup>2</sup>", "H<sub>2</sub>O"]);
});

it.each([
  ["after a line break", "一行目  \nm<sup>2</sup>", "一行目<br>\nm<sup>2</sup>"],
  ["after a closing tag alone", "記号 </sub> は m<sup>2</sup>", "記号  は m<sup>2</sup>"],
  ["within raised text", "a<sup>b<sub>c</sub>d<sup>e</sup>f</sup>g", "a<sup>b<sub>c</sub>d<sup>e</sup>f</sup>g"],
  ["around a closing tag of the other kind", "a<sup>b</sub>c</sup>d", "a<sup>bc</sup>d"],
  ["around text that spells a tag", "a<sup>&lt;/sup&gt;</sup>b", "a<sup>&lt;/sup&gt;</sup>b"],
])("draws raised and lowered text %s", (_, markdown, html) => {
  const { container } = render(<MarkdownPreview markdown={markdown} />);
  expect(container.querySelector("p")?.innerHTML).toBe(html);
});

it.each([
  ["an opening tag alone", "記号 <sup> の説明 **太字**", "記号  の説明 <strong>太字</strong>"],
  ["a closing tag alone", "記号 </sub> の説明", "記号  の説明"],
  ["an opening tag before a pair", "記号 <sup> は m<sup>2</sup> と書く", "記号  は m<sup>2</sup> と書く"],
  ["an opening tag within a pair", "a<sup>b<sub>c</sup>d</sub>e", "a<sup>bc</sup>de"],
  ["tags on different lines", "記号 <sup> の説明\n記号 </sup> の説明", "記号  の説明\n記号  の説明"],
  ["tags on either side of a line break", "記号 <sup> の説明<br>記号 </sup> の説明", "記号  の説明<br>記号  の説明"],
  ["tags on either side of bold text over two lines", "記号 <sup> は **太い\n字** で </sup> と書く", "記号  は <strong>太い\n字</strong> で  と書く"],
  ["a pair within which another tag spans two lines", "a<sup>b<i\nx>c</sup>d", "abcd"],
  ["a closing tag after one in bold text took its opening tag", "a<sup>b **c</sup>** d</sup>e", "ab <strong>c</strong> de"],
  ["two marks whose text Markdown reads as emphasis across them", "2<sup>a*b</sup>と3<sup>c*d</sup>", "2a<em>bと3c</em>d"],
  ["two raised asterisks, which Markdown reads as emphasis", "価格<sup>*</sup> と数量<sup>*</sup> は税抜", "価格<em> と数量</em> は税抜"],
])("leaves the text as it is around %s", (_, markdown, html) => {
  const { container } = render(<MarkdownPreview markdown={`${markdown}\n\n次の段落`} />);
  expect([...container.querySelectorAll("p")].map((p) => p.innerHTML)).toEqual([html, "次の段落"]);
});

it("does not raise the paragraphs between two tags that stand on lines of their own", () => {
  const { container } = render(<MarkdownPreview markdown={"<sup>\n\n本文\n\n</sup>\n"} />);
  expect(screen.getByText("本文")).toBeDefined();
  expect(container.querySelector("sup")).toBeNull();
});

it("asks for a picture by its file name as written, encoded once", () => {
  const files = (name: string) => `files/${encodeURIComponent(name)}`;
  const { container } = render(<MarkdownPreview files={files} markdown={"![](グラフ.png)\n\n![](<my pic.png>)\n\n![](a%2Fb.png)\n\n![](%E0%A4%A.png)"} />);
  expect([...container.querySelectorAll("img")].map((img) => img.getAttribute("src"))).toEqual([
    "files/%E3%82%B0%E3%83%A9%E3%83%95.png",
    "files/my%20pic.png",
  ]);
  expect(screen.getByText(/Picture a%2Fb.png/)).toBeDefined();
});

it("draws a mermaid code block as a diagram instead of showing its code", () => {
  const { container } = render(<MarkdownPreview markdown={"```mermaid\nflowchart TD\n  a --> b\n```\n"} />);
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
  expect(container.querySelector("pre")).toBeNull();
});
