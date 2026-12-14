import type { Link, UsePictureGestures } from "../usePictureGestures";

export type LinkLayerProps = {
  links: Link[];
  /** The drawn box selected, by its place in the page's areas reply; null when none is. */
  selected: number | null;
  /** The link being dragged out of a box; null when none is. */
  linking: UsePictureGestures["linking"];
  /** Selects the box a link goes from. */
  onSelect: (index: number) => void;
  /** Takes the link off the box at index. */
  onUnlink: (index: number) => void;
};
