import type { ReactNode } from "react";
import type { Crumb } from "@/components/ui/Breadcrumbs";
import type { ProgressState } from "@/hooks/documents/useProgresses";
import type { ReviewedMark } from "../useReviewedMark";
import type { Sending } from "../useSending";

export type DocumentHeaderProps = {
  /** The document's name; null until it is read. */
  name: string | null;
  progress: ProgressState;
  /** The views above the document: the list, then its folder when it is in one. */
  trail: Crumb[];
  reviewed: ReviewedMark;
  sending: Sending;
  /** The line to paste into Claude Code when nothing there waits for comments; null until the document is read. */
  command: string | null;
  /** Where the document stands with herdr, shown beside its state. */
  pane?: ReactNode;
};
