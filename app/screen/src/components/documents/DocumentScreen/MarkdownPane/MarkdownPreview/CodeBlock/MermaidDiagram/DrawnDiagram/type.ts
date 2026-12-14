import type { RefCallback } from "react";
import type { Drawn } from "@/components/documents/DocumentScreen/MarkdownPane/MarkdownPreview/CodeBlock/MermaidDiagram/useMermaidDiagram";

export type DrawnDiagramProps = {
  /** The drawing, shown in the pane through `show` and copied into the dialog. */
  drawn: Drawn;
  /** The ref of the element the drawing is shown in, in the pane. */
  show: RefCallback<HTMLElement>;
};
