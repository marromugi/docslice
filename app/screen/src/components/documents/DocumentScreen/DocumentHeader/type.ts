import type { Crumb } from "@/components/ui/Breadcrumbs";
import type { ProgressState } from "@/hooks/documents/useProgress";
import type { Send } from "@/lib/documents/readFeedback";

export type DocumentHeaderProps = {
  /** The document's name; null until it is read. */
  name: string | null;
  progress: ProgressState;
  /** The views above the document: the list, then its folder when it is in one. */
  trail: Crumb[];
  /** How many things the draft will send. */
  drafts: number;
  canSend: boolean;
  sending: boolean;
  onSend: () => void;
  /** The last send, while it is shown. */
  sent: Send | null;
  /** Why the last send failed; null when it didn't. */
  sendProblem: string | null;
  /** Stops showing the last send or why it failed. */
  onClose: () => void;
};
