import type { PageBox } from "@/lib/documents/pageBoxes";

export type DrawnBoxFrameProps = {
  /** The box, where it is shown now. */
  box: PageBox;
  selected: boolean;
  /** It can be moved and resized now. */
  canEdit: boolean;
  /** Selects the box, by its place among the page's boxes. */
  onSelect: (index: number) => void;
};
