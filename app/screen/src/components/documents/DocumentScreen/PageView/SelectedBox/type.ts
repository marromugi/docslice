import type { PageBox } from "@/lib/documents/pageBoxes";

export type SelectedBoxProps = {
  box: PageBox;
  /** The draft can't be changed now. */
  disabled: boolean;
  onTakeOut: () => void;
};
