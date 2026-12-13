import type { RefCallback } from "react";

export type MermaidDiagram = {
  state: { status: "drawing" } | { status: "drawn" } | { status: "failed"; reason: string };
  /** The ref of the element the drawing is shown in. */
  show: RefCallback<HTMLDivElement>;
};
