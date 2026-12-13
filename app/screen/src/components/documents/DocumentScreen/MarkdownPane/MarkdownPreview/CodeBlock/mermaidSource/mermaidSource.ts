import type { ExtraProps } from "react-markdown";

type Node = NonNullable<ExtraProps["node"]>;

/** The text of a fenced code block marked `mermaid`, given its <pre>; null for any other block. */
export function mermaidSource(pre: Node | undefined): string | null {
  const code = pre?.children.find((child) => child.type === "element");
  if (code?.type !== "element" || code.tagName !== "code") return null;
  const classes = code.properties.className;
  if (!Array.isArray(classes) || !classes.includes("language-mermaid")) return null;
  return textOf(code);
}

function textOf(node: Node | Node["children"][number]): string {
  if (node.type === "text") return node.value;
  if (node.type === "element") return node.children.map(textOf).join("");
  return "";
}
