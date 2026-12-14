import type { ProgressState } from "@/hooks/documents/useProgress";
import type { DraftItem, DraftRemoval, Shown } from "@/lib/documents/draftItems";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Doubt } from "@/lib/documents/readPage";
import type { DrawnBox, Reply } from "@/lib/documents/reply";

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
    saveProblem: string | null;
  };
  onAnswer: (reply: Reply) => void;
  /** Puts a note on an area of the shown page in the draft. */
  onNote: (box: DrawnBox) => Promise<boolean>;
  onRemove: (removal: DraftRemoval) => void;
};
