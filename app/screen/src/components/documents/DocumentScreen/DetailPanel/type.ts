import type { ProgressState } from "@/hooks/documents/useProgress";
import type { Doubt } from "@/lib/documents/readPage";

export type DetailPanelProps = {
  progress: ProgressState;
  /** The shown page's doubts; null until the page is read, and for a page not built. */
  doubts: Doubt[] | null;
  onSelectArea: (area: number) => void;
};
