// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import Markdown from "react-markdown";
import { afterEach, expect, it, vi } from "vitest";
import { CodeBlock } from "./CodeBlock";

const draw = vi.hoisted(() => vi.fn<(source: string) => Promise<unknown>>());
vi.mock("./MermaidDiagram/useMermaidDiagram/drawMermaid", () => ({ drawMermaid: draw }));

afterEach(() => {
  cleanup();
  draw.mockReset();
});

function show(markdown: string) {
  return render(<Markdown components={{ pre: CodeBlock }}>{markdown}</Markdown>);
}

const flow = "```mermaid\nflowchart TD\n  a --> b\n```\n";

it("draws a mermaid block as its diagram, in a shadow root with its styles", async () => {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  const sheet = new CSSStyleSheet();
  draw.mockResolvedValue({ ok: true, svg, sheet });
  const { container } = show(flow);
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
  await vi.waitFor(() => {
    expect(container.querySelector("div")?.shadowRoot?.firstChild).toBe(svg);
  });
  expect(draw).toHaveBeenCalledWith("flowchart TD\n  a --> b\n");
  expect(container.querySelector("div")?.shadowRoot?.adoptedStyleSheets).toEqual([sheet]);
  expect(container.querySelector("pre")).toBeNull();
});

it("shows a diagram that can't be drawn as its code, with why", async () => {
  draw.mockResolvedValue({ ok: false, reason: "Parse error on line 2" });
  const { container } = show(flow);
  expect(await screen.findByText("This diagram couldn't be drawn, so its code is shown: Parse error on line 2.")).toBeDefined();
  expect(container.querySelector("pre code")?.textContent).toBe("flowchart TD\n  a --> b\n");
});

it("keeps any other code block as code, without loading mermaid", () => {
  const { container } = show("```ts\nconst a = 1;\n```\n");
  expect(container.querySelector("pre code")?.textContent).toBe("const a = 1;\n");
  expect(draw).not.toHaveBeenCalled();
});
