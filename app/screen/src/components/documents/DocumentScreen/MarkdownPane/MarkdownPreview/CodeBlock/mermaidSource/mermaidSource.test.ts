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
