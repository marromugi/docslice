import type { Crumb } from "@/components/ui/Breadcrumbs";
import type { ReadState } from "@/hooks/documents/useRead";
import type { PageItem } from "./pageItems";

export type UseDocumentScreen = {
  /** The document's name; null until it is read. */
  name: string | null;
  /** The views above this one: the document list, then the document's folder when it is in one and is read. */
  trail: Crumb[];
  pages: ReadState<PageItem[]>;
  /** What the shown page is called. */
  title: string;
  /** The shown page's picture. */
  picture: string;
};
