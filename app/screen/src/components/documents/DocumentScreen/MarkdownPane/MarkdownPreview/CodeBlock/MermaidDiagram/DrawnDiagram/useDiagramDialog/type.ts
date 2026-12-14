import type { KeyboardEventHandler, PointerEventHandler, RefCallback } from "react";

export type UseDiagramDialog = {
  /** The ref of the <dialog>. */
  dialog: RefCallback<HTMLDialogElement>;
  /** The ref of the element that scrolls the diagram. */
  viewport: RefCallback<HTMLDivElement>;
  /** The ref of the element the diagram's copy is shown in. */
  diagram: RefCallback<HTMLDivElement>;
  /** The width the diagram is drawn at, in pixels. */
  width: number;
  /** The scale, in percent of the diagram's own size. */
  percent: number;
  /** The space kept around the diagram, in pixels. */
  edge: number;
  open: () => void;
  close: () => void;
  zoomIn: () => void;
  zoomOut: () => void;
  fit: () => void;
  ownSize: () => void;
  onKeyDown: KeyboardEventHandler<HTMLDialogElement>;
  onPointerDown: PointerEventHandler<HTMLDivElement>;
  onPointerMove: PointerEventHandler<HTMLDivElement>;
  /** Ends a drag: on pointerup, pointercancel, and lostpointercapture. */
  onPointerUp: PointerEventHandler<HTMLDivElement>;
};
