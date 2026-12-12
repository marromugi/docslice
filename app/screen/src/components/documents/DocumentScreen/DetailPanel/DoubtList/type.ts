import type { DraftRemoval } from "@/lib/documents/draftItems";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Doubt } from "@/lib/documents/readPage";
import type { Reply } from "@/lib/documents/reply";

export type DoubtListProps = {
  /** null until the page is read, and for a page not built. */
  doubts: Doubt[] | null;
  /** The page the doubts are on. */
  page: number;
  /** The page's areas by number. */
  areas: readonly number[];
  /** What the draft holds for each doubt, by its id. */
  drafts: ReadonlyMap<string, KeptReply>;
  /** The draft can't be changed now. */
  disabled: boolean;
  onAnswer: (reply: Reply) => void;
  onRemove: (removal: DraftRemoval) => void;
};
