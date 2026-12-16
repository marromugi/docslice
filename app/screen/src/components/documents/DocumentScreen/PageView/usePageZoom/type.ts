import type { KeyboardEventHandler, RefCallback } from "react";

/** A point on the screen, in pixels. */
export type Point = { x: number; y: number };

export type UsePageZoom = {
  /** How wide the picture is drawn, as a share of the pane's width. */
  scale: number;
  /** The scale, in percent of the pane's width. */
  percent: number;
  canZoomIn: boolean;
  canZoomOut: boolean;
  zoomIn: () => void;
  zoomOut: () => void;
  /** Back to the pane's width. */
  fit: () => void;
  /** Zooms by factor, keeping the point of the picture at `at` on the screen where it is. */
  zoomBy: (factor: number, at: Point) => void;
  /** Moves the picture on the screen by `by`, scrolling the pane the other way. */
  panBy: (by: Point) => void;
  /** The element that scrolls the picture; null before it is placed. */
  scroller: () => HTMLElement | null;
  /** The ref of the element that scrolls the picture, which takes ctrl or ⌘ with the wheel (a trackpad's pinch). */
  scrollerRef: RefCallback<HTMLDivElement>;
  /** The ref of the picture with its frames and boxes. */
  stageRef: RefCallback<HTMLDivElement>;
  /** The keys + - 0, from anywhere in the pane but a text field. */
  onKeyDown: KeyboardEventHandler<HTMLDivElement>;
};
