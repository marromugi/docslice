import type { ReadState } from "@/hooks/documents/useRead";
import type { Page } from "@/lib/documents/readPage";

export type PageViewProps = {
  page: ReadState<Page>;
  /** What the page is called. */
  title: string;
  /** How many areas and doubts the page has; null when unknown. */
  areas: number | null;
  doubts: number | null;
  /** The page's picture. */
  picture: string;
  /** The areas some doubt is about. */
  doubted: ReadonlySet<number>;
  selected: number | null;
  onSelect: (area: number) => void;
};
