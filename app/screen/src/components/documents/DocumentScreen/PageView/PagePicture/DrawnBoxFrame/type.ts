import type { Placed } from "@/lib/documents/linkLines";

export type DrawnBoxFrameProps = {
  /** The box, where it is shown now. */
  box: Placed;
  selected: boolean;
  /** It can be moved, resized and linked now. */
  canEdit: boolean;
  /** Selects the box, by its place in the page's areas reply. */
  onSelect: (index: number) => void;
};
