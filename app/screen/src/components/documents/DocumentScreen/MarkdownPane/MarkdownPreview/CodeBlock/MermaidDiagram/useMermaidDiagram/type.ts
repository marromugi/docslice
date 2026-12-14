import type { RefCallback } from "react";
import type { Drawn } from "./drawMermaid";

export type UseMermaidDiagram = {
  /** drawn: shown in the pane and opened larger; sizeless: drawn without a size, so shown in the pane only. */
  state:
    | { status: "drawing" }
    | { status: "drawn"; drawn: Drawn }
    | { status: "sizeless" }
    | { status: "failed"; reason: string };
  /** The ref of the element the drawing is shown in. */
  show: RefCallback<HTMLElement>;
};
