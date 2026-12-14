import type { RefCallback } from "react";

export type DrawnDiagramProps = {
  /** The drawing, shown in the pane through `show` and copied into the dialog. */
  svg: SVGSVGElement;
  /** The drawing's styles. */
  sheet: CSSStyleSheet;
  /** The ref of the element the drawing is shown in, in the pane. */
  show: RefCallback<HTMLElement>;
};
