import type { LinkProps } from "@/hooks/common/useRoute";
import type { ProgressState } from "@/hooks/documents/useProgress";

export type DocumentHeaderProps = {
  /** The document's name; null until it is read. */
  name: string | null;
  progress: ProgressState;
  /** Back to the document list. */
  back: LinkProps;
};
