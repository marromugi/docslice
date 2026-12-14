import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import type { At, DrawnBox } from "@/lib/documents/reply";

export type DrawnBoxFormProps = {
  /** The letter the box gets in the draft. */
  letter: string;
  /** Where it was drawn, as fractions of the picture. */
  at: At;
  /** The page's boxes in the draft. */
  boxes: readonly PageBox[];
  /** The page's areas. */
  areas: readonly Area[];
  /** The draft can't be changed now. */
  disabled: boolean;
  onAdd: (box: DrawnBox) => void;
  onCancel: () => void;
};
