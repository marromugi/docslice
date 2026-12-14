import type { ExtraProps } from "react-markdown";
import { expect, it } from "vitest";
import { mermaidSource } from "./mermaidSource";

type Element = NonNullable<ExtraProps["node"]>;

function pre(className: string[] | undefined, text: string): Element {
  return {
    type: "element",
    tagName: "pre",
    properties: {},
    children: [{ type: "element", tagName: "code", properties: className === undefined ? {} : { className }, children: [{ type: "text", value: text }] }],
  };
}

it("gives the text of a block marked mermaid", () => {
  expect(mermaidSource(pre(["language-mermaid"], "flowchart TD\n  a --> b\n"))).toBe("flowchart TD\n  a --> b\n");
});

it.each([
  ["another language", ["language-ts"]],
  ["no language", undefined],
])("gives null for a block in %s", (_, className) => {
  expect(mermaidSource(pre(className, "a --> b"))).toBeNull();
});

it("gives null for a <pre> holding no <code>, and for none", () => {
  expect(mermaidSource({ type: "element", tagName: "pre", properties: {}, children: [{ type: "text", value: "x" }] })).toBeNull();
  expect(mermaidSource(undefined)).toBeNull();
});

it("finds the <code> after text before it, and joins text split across elements as written", () => {
  const node: Element = {
    type: "element",
    tagName: "pre",
    properties: {},
    children: [
      { type: "text", value: "\n" },
      {
        type: "element",
        tagName: "code",
        properties: { className: ["language-mermaid"] },
        children: [
          { type: "element", tagName: "span", properties: {}, children: [{ type: "text", value: "flowchart" }] },
          { type: "text", value: " TD\n" },
        ],
      },
    ],
  };
  expect(mermaidSource(node)).toBe("flowchart TD\n");
});

it("gives null when the <pre>'s first element is not <code>", () => {
  const node: Element = {
    type: "element",
    tagName: "pre",
    properties: {},
    children: [{ type: "element", tagName: "span", properties: { className: ["language-mermaid"] }, children: [{ type: "text", value: "a" }] }],
  };
  expect(mermaidSource(node)).toBeNull();
});
