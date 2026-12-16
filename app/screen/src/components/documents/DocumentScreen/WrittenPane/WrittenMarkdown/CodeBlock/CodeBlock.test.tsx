// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { StrictMode } from "react";
import Markdown from "react-markdown";
import { afterEach, expect, it, vi } from "vitest";
import { ErrorBoundary } from "@/components/ui/ErrorBoundary";
import { CodeBlock } from "./CodeBlock";

const draw = vi.hoisted(() => vi.fn<(source: string) => Promise<unknown>>());
vi.mock("./MermaidDiagram/useMermaidDiagram/drawMermaid", () => ({ drawMermaid: draw }));

afterEach(() => {
  cleanup();
  draw.mockReset();
  vi.restoreAllMocks();
});

function view(markdown: string) {
  return (
    <StrictMode>
      <ErrorBoundary>
        <Markdown components={{ pre: CodeBlock }}>{markdown}</Markdown>
      </ErrorBoundary>
    </StrictMode>
  );
}

function show(markdown: string) {
  return render(view(markdown));
}

function mermaid(source: string) {
  return "```mermaid\n" + source + "```\n";
}

function drawing(name: string) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.id = name;
  return { ok: true, svg, sheet: new CSSStyleSheet(), size: { width: 400, height: 200 } };
}

/** The element the pane shows the drawing in. */
function paneRoot() {
  return screen.queryByRole("button", { name: "Open the diagram larger" })?.previousElementSibling;
}

const flow = mermaid("flowchart TD\n  a --> b\n");

it("draws a mermaid block as its diagram, with its styles while it is shown", async () => {
  const drawn = drawing("a");
  draw.mockResolvedValue(drawn);
  const { container } = show(flow);
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
  await vi.waitFor(() => {
    expect(paneRoot()?.firstChild).toBe(drawn.svg);
  });
  expect(draw).toHaveBeenCalledWith("flowchart TD\n  a --> b\n");
  expect(document.adoptedStyleSheets).toEqual([drawn.sheet]);
  expect(container.querySelector("pre")).toBeNull();
  cleanup();
  expect(document.adoptedStyleSheets).toEqual([]);
});

it("opens the diagram it drew, with its styles, larger", async () => {
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  const drawn = drawing("a");
  draw.mockResolvedValue(drawn);
  show(flow);
  const button = await screen.findByRole("button", { name: "Open the diagram larger" });
  act(() => {
    button.click();
  });
  const root = screen.getByLabelText("The diagram, zoomed").querySelector(":scope > div > div")?.shadowRoot;
  expect(root?.querySelector("svg")?.id).toBe("a");
  expect(root?.adoptedStyleSheets[0]).toBe(drawn.sheet);
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
});

it("draws a diagram that has no size in the pane, with nothing to open it larger", async () => {
  const drawn = { ...drawing("info"), size: null };
  draw.mockResolvedValue(drawn);
  const { container } = show(flow);
  await vi.waitFor(() => {
    expect(container.querySelector("div")?.firstChild).toBe(drawn.svg);
  });
  expect(screen.queryByRole("button", { name: "Open the diagram larger" })).toBeNull();
});

it("shows a diagram that can't be drawn as its code, with why, in red", async () => {
  draw.mockResolvedValue({ ok: false, reason: "Parse error on line 2" });
  const { container } = show(flow);
  const reason = await screen.findByText("This diagram couldn't be drawn, so its code is shown: Parse error on line 2.");
  expect(reason.classList.contains("text-error")).toBe(true);
  expect(container.querySelector("pre code")?.textContent).toBe("flowchart TD\n  a --> b\n");
});

it("draws the new diagram when the block's text changes", async () => {
  draw.mockImplementation((source) => Promise.resolve(drawing(source.trim())));
  const { rerender } = show(mermaid("graph A\n"));
  await vi.waitFor(() => {
    expect(paneRoot()?.querySelector("svg")?.id).toBe("graph A");
  });
  rerender(view(mermaid("graph B\n")));
  await vi.waitFor(() => {
    expect(paneRoot()?.querySelector("svg")?.id).toBe("graph B");
  });
});

it("stops showing the old diagram as soon as the block's text changes", async () => {
  draw.mockImplementation((source) => (source.startsWith("graph A") ? Promise.resolve(drawing("A")) : new Promise(() => undefined)));
  const { rerender } = show(mermaid("graph A\n"));
  await vi.waitFor(() => {
    expect(paneRoot()?.querySelector("svg")?.id).toBe("A");
  });
  rerender(view(mermaid("graph B\n")));
  expect(screen.getByText("Drawing the diagram…")).toBeDefined();
});

it("drops a drawing that comes after the block's text has changed", async () => {
  let finishA: (value: unknown) => void = () => undefined;
  draw.mockImplementation((source) =>
    source.startsWith("graph A") ? new Promise((resolve) => (finishA = resolve)) : Promise.resolve(drawing("B")),
  );
  const { rerender } = show(mermaid("graph A\n"));
  rerender(view(mermaid("graph B\n")));
  await vi.waitFor(() => {
    expect(paneRoot()?.querySelector("svg")?.id).toBe("B");
  });
  await act(async () => {
    finishA(drawing("A"));
    await Promise.resolve();
  });
  expect(paneRoot()?.querySelector("svg")?.id).toBe("B");
});

it("lets the error boundary show a failure drawMermaid does not return", async () => {
  vi.spyOn(console, "error").mockImplementation(() => undefined);
  draw.mockRejectedValue(new Error("mermaid drew no <svg>"));
  show(flow);
  expect(await screen.findByText(/^Something went wrong on this page/)).toBeDefined();
});

it("keeps any other code block as code, without loading mermaid", () => {
  const { container } = show("```ts\nconst a = 1;\n```\n");
  expect(container.querySelector("pre code")?.textContent).toBe("const a = 1;\n");
  expect(draw).not.toHaveBeenCalled();
});
