import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";

export type BoxInspectorProps = {
  box: PageBox;
  /** The page's boxes, in the draft or last sent. */
  boxes: readonly PageBox[];
  /** The page's areas. */
  areas: readonly Area[];
  /** The draft can't be changed now. */
  disabled: boolean;
  onKind: (kind: string) => void;
  onSaid: (said: string) => void;
  /** Keeps how the box's text is to be laid out; null where no layout is asked of a box: any document but slides. */
  onLayout: ((words: string) => void) | null;
  /** Links the box to a box's letter or an area's number, or to nothing. */
  onLink: (to: string | number | null) => void;
  onAs: (as: "on" | "refer") => void;
  onTakeOut: () => void;
};
