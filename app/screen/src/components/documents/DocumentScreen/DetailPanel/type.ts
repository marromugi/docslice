import type { ProgressState } from "@/hooks/documents/useProgress";
import type { DraftItem } from "@/lib/documents/draftItems";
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
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
    /** Why it couldn't be read; null when it was or is still being read. */
    readProblem: string | null;
    items: DraftItem[];
    onDoubts: ReadonlyMap<string, KeptReply>;
    saveProblem: string | null;
  };
  onAnswer: (reply: Reply) => void;
  /** Takes the reply with that id out of the draft. */
  onRemove: (replyId: number) => void;
};
