export type PageZoomProps = {
  /** The scale, in percent of the pane's width. */
  percent: number;
  canZoomIn: boolean;
  canZoomOut: boolean;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onFit: () => void;
};
