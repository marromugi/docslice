// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import Markdown from "react-markdown";
import { afterEach, expect, it, vi } from "vitest";
import { CodeBlock } from "./CodeBlock";

// The chunk that draws diagrams fails to load, as it does when the app was rebuilt under an open page.
vi.mock("./MermaidDiagram/useMermaidDiagram/drawMermaid", () => {
  throw new Error("Failed to fetch dynamically imported module");
});

afterEach(cleanup);

it("shows the diagram's code, and says to reload, when the part that draws diagrams can't be loaded", async () => {
  const { container } = render(<Markdown components={{ pre: CodeBlock }}>{"```mermaid\nflowchart TD\n  a --> b\n```\n"}</Markdown>);
  expect(
    await screen.findByText("This diagram couldn't be drawn, so its code is shown: the part of this page that draws diagrams couldn't be loaded. Reload the page."),
  ).toBeDefined();
  expect(container.querySelector("pre code")?.textContent).toBe("flowchart TD\n  a --> b\n");
});
