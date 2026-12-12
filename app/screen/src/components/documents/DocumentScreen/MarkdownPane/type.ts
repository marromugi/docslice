import type { ReadState } from "@/hooks/documents/useRead";
import type { Page } from "@/lib/documents/readPage";
import type { AreaLines } from "@/components/documents/DocumentScreen/useDocumentScreen";

export type MarkdownPaneProps = {
  page: ReadState<Page>;
  /** What page.md holds of the selected area. */
  lines: AreaLines;
};
