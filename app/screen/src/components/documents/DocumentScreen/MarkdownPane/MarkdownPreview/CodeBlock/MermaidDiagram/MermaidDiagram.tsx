import { Note } from "@/components/ui/Note";
import { DrawnDiagram } from "./DrawnDiagram";
import type { MermaidDiagramProps } from "./type";
import { useMermaidDiagram } from "./useMermaidDiagram";

/** A Mermaid code block drawn as its diagram, which opens larger when clicked; one that can't be drawn stays code, with why. */
export function MermaidDiagram({ source }: MermaidDiagramProps) {
  const { state, show } = useMermaidDiagram(source);
  switch (state.status) {
    case "drawing":
      return <Note className="my-2 text-xs">Drawing the diagram…</Note>;
    case "drawn":
      return <DrawnDiagram drawn={state.drawn} show={show} />;
    case "sizeless":
      return <div ref={show} className="my-2 overflow-x-auto" />;
    case "failed":
      return (
        <div className="my-2">
          <Note tone="error" className="text-xs">
            This diagram couldn&apos;t be drawn, so its code is shown: {state.reason}.
          </Note>
          <pre>
            <code className="language-mermaid">{source}</code>
          </pre>
        </div>
      );
    default: {
      const unknown: never = state;
      throw new Error(`no view for diagram ${JSON.stringify(unknown)}`);
    }
  }
}
