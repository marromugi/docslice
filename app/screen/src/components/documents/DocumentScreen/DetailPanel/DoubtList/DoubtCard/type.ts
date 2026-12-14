import type { Doubt } from "@/lib/documents/readPage";
import type { Reply } from "@/lib/documents/reply";

export type DoubtCardProps = {
  doubt: Doubt;
  /** The page the doubt is on. */
  page: number;
  /** The page's areas by number, to put loose things into when the doubt names none. */
  areas: readonly number[];
  /** What the draft holds for the doubt. */
  draft: Reply | undefined;
  /** The draft can't be changed now. */
  disabled: boolean;
  onAnswer: (reply: Reply) => void;
  /** Takes what the draft holds for the doubt out of it. */
  onRemove: () => void;
};
