import type { Crumb } from "@/components/ui/Breadcrumbs";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Shown } from "@/lib/documents/draftItems";
import type { Doubt } from "@/lib/documents/readPage";
import type { AreaLines } from "./linesOfArea";
import type { PageItem } from "./pageItems";

export type UseDocumentScreen = {
  /** The document's name; null until it is read. */
  name: string | null;
  /** The document is slides (.pptx); false until it is read. */
  slides: boolean;
  /** The views above this one: the document list, then the document's folder when it is in one and is read. */
  trail: Crumb[];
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
  /** Selects an area by its number, or lets the selected one go with null. */
  select: (area: number | null) => void;
  lines: AreaLines;
  /** The shown page and its areas, once it is read and built; null otherwise. */
  shown: Shown | null;
  /** The numbers of the shown page's areas. */
  areaNumbers: number[];
  /** The selected area, with the box a note on it is put as; null when none is. */
  selectedArea: Shown["areas"][number] | null;
};
