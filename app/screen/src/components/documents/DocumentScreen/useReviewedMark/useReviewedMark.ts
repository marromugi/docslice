import { useState } from "react";
import type { DocumentPages } from "@/lib/documents/readDocument";
import { setReviewed } from "@/lib/documents/setReviewed";
import { whyNotReviewed } from "@/lib/documents/whyNotReviewed";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";

export type ReviewedMark = {
  reviewed: boolean;
  /** Why the document can't be marked reviewed yet; null when it can, or when it is marked and the mark can come off. */
  why: string | null;
  busy: boolean;
  /** Why the last change of the mark failed, in words for people. */
  problem: string | null;
  toggle: () => void;
};

/** The person's mark that the document shown is reviewed. A change the app takes is shown at once through change. */
export function useReviewedMark(shown: DocumentPages | undefined, change: (value: DocumentPages) => void): ReviewedMark {
  const [state, setState] = useState<{ busy: boolean; problem: string | null }>({ busy: false, problem: null });
  const reviewed = shown?.document.reviewed ?? false;
  const why = shown === undefined ? "Loading…" : reviewed ? null : whyNotReviewed(shown.progress);
  return {
    ...state,
    reviewed,
    why,
    toggle: () => {
      if (shown === undefined || state.busy || why !== null) return;
      setState({ busy: true, problem: null });
      void setReviewed(shown.document.id, !reviewed).then((written) => {
        if (written.ok) change({ ...shown, document: written.value });
        setState({ busy: false, problem: written.ok ? null : writeFailureMessage(written, reviewed ? "take the reviewed mark off" : "mark the document reviewed") });
      });
    },
  };
}
