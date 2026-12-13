export type PageToolbarProps = {
  title: string;
  /** How many areas and doubts the page has; null when unknown. */
  areas: number | null;
  doubts: number | null;
  /** A box is being drawn. */
  drawing: boolean;
  /** The page holds as many boxes as the draft takes for it. */
  full: boolean;
  /** A box can be drawn: the page has a picture and the draft is read. */
  canDraw: boolean;
  /** Starts drawing a box, or stops it. */
  onDraw: () => void;
};
