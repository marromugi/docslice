import type { LinkProps } from "@/hooks/common/useRoute";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Doubt, Lines } from "@/lib/documents/readPage";

/** What page.md holds of the selected area. */
export type AreaLines =
  | { state: "none" }
  | { state: "lines"; area: number; lines: Lines }
  /** The page was built before build kept each area's lines; said whether an area is selected or not. */
  | { state: "notKept" }
  /** Nothing in page.md was written from the area. */
  | { state: "notWritten"; area: number };

/** One page as the page list shows it. */
export type PageItem = {
  n: number;
  title: string;
  /** The page's picture; null when it has none to show. */
  picture: string | null;
  /** How many doubts the page has; null when unknown. */
  doubts: number | null;
  /** What is unusual about the page, such as not being built; null when nothing is. */
  note: string | null;
  current: boolean;
  link: LinkProps;
};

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
