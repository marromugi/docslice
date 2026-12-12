import type { LinkProps } from "@/hooks/common/useRoute";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Doubt } from "@/lib/documents/readPage";
import type { AreaLines } from "./linesOfArea";
import type { PageItem } from "./pageItems";

export type UseDocumentScreen = {
  /** The document's name; null until it is read. */
  name: string | null;
  /** Back to the document list. */
  back: LinkProps;
  pages: ReadState<PageItem[]>;
  /** What the shown page is called. */
  title: string;
  /** How many areas the shown page has, and how many doubts; null when unknown. */
  areaCount: number | null;
  doubtCount: number | null;
  /** The shown page's doubts; null until the page is read, and for a page not built. */
  doubts: Doubt[] | null;
  /** The shown page's picture. */
  picture: string;
  /** The areas of the shown page some doubt is about. */
  doubted: ReadonlySet<number>;
  /** The selected area of the shown page, by its number; null when none is. */
  selected: number | null;
  select: (area: number) => void;
  lines: AreaLines;
};
