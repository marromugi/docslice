import type { Doubt } from "@/lib/documents/readPage";

export type DoubtListProps = {
  /** null until the page is read, and for a page not built. */
  doubts: Doubt[] | null;
  onSelectArea: (area: number) => void;
};
