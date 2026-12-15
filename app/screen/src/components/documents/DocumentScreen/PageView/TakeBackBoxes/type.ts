import type { PageBox } from "@/lib/documents/pageBoxes";

export type TakeBackBoxesProps = {
  /** The page's boxes, in the draft or last sent; one or more. */
  boxes: readonly PageBox[];
  /** The draft can't be changed now. */
  disabled: boolean;
  onTakeBack: () => void;
};
