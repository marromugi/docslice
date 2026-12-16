import type { ProgressState } from "@/hooks/documents/useProgress";
import type { DraftItem } from "@/lib/documents/draftItems";

export type DetailPanelProps = {
  progress: ProgressState;
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It can be changed now. */
    ready: boolean;
    /** Why it couldn't be read; null when it was or is still being read. */
    readProblem: string | null;
    items: DraftItem[];
    saveProblem: string | null;
  };
  /** Takes the reply with that id out of the draft. */
  onRemove: (replyId: number) => void;
};
