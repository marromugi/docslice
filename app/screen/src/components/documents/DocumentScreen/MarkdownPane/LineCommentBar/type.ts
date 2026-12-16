import type { ChosenLines } from "@/components/documents/DocumentScreen/MarkdownPane/useLineComments";

export type LineCommentBarProps = {
  chosen: ChosenLines;
  /** The draft can't be changed now. */
  disabled: boolean;
};
