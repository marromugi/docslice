import { MermaidDiagram } from "./MermaidDiagram";
import { mermaidSource } from "./mermaidSource";
import type { CodeBlockProps } from "./type";

/** A fenced code block: a Mermaid one drawn as its diagram, any other as its code. */
export function CodeBlock({ node, ...props }: CodeBlockProps) {
  const source = mermaidSource(node);
  return source === null ? <pre {...props} /> : <MermaidDiagram source={source} />;
}
