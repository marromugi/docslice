import type { ProgressState } from "@/hooks/documents/useProgress";
import type { DraftItem, DraftRemoval, Shown } from "@/lib/documents/draftItems";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Doubt } from "@/lib/documents/readPage";
import type { Reply } from "@/lib/documents/reply";

export type DetailPanelProps = {
  progress: ProgressState;
  /** The shown page's doubts; null until the page is read, and for a page not built. */
  doubts: Doubt[] | null;
  /** The shown page. */
  page: number;
  /** The shown page's areas by number. */
  areas: readonly number[];
  /** The selected area; null when none is. */
  selected: Shown["areas"][number] | null;
  /** How many boxes stand on the shown page, notes on its areas included. */
  boxes: number;
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
    /** Why it couldn't be read; null when it was or is still being read. */
    readProblem: string | null;
    items: DraftItem[];
    /** What was sent and still stands, which the draft doesn't repeat. */
    sentItems: DraftItem[];
    onDoubts: ReadonlyMap<string, KeptReply>;
    onAreas: ReadonlyMap<number, string>;
    /** Whether the shown page is to be read in the order of its boxes; null until the page is read, and for a page
     * without areas. */
    ordered: boolean | null;
    saveProblem: string | null;
  };
  onAnswer: (reply: Reply) => void;
  /** Puts a note on an area of the shown page in the draft; resolves to whether the draft took it. */
  onNote: (on: Shown["areas"][number], said: string) => Promise<boolean>;
  /** Says whether the shown page is to be read in the order of its boxes. */
  onOrder: (ordered: boolean) => void;
  onRemove: (removal: DraftRemoval) => void;
};
