import type { PageBox } from "@/lib/documents/pageBoxes";

export type DrawnBoxFrameProps = {
  box: PageBox;
  selected: boolean;
  /** Selects the box, by its place in the page's areas reply. */
  onSelect: (index: number) => void;
};
