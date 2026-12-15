import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** One box of a page's areas reply. */
export type PageBox = {
  /** Its place in the reply, from 0. */
  index: number;
  /** The letter the CLI names it by. */
  letter: string;
  box: DrawnBox;
  /** The area it is on, with a note or another kind for it; null for a box a person drew. */
  area: Area | null;
  /** What it is linked to, by the letter or number that names it now; undefined when it is linked to nothing, or to an
   * area that is gone. */
  linkedTo: string | number | undefined;
};
