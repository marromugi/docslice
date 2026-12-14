import type { RefCallback } from "react";

export type UseMermaidDiagram = {
  state: { status: "drawing" } | { status: "drawn"; svg: SVGSVGElement; sheet: CSSStyleSheet } | { status: "failed"; reason: string };
  /** The ref of the element the drawing is shown in. */
  show: RefCallback<HTMLElement>;
};
