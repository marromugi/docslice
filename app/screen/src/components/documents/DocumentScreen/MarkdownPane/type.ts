import type { PageFiles } from "./MarkdownPreview/PreviewPicture";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Page } from "@/lib/documents/readPage";
import type { AreaLines } from "@/components/documents/DocumentScreen/useDocumentScreen";

export type MarkdownPaneProps = {
  /** The page's number. */
  n: number;
  page: ReadState<Page>;
  /** What page.md holds of the selected area. */
  lines: AreaLines;
  /** Where the pictures beside page.md are. */
  files: PageFiles;
  /** Puts markdown in place of page.md, edited from the one whose markdownMark is was; resolves to why it couldn't, or
   * undefined when it did. */
  onSave: (markdown: string, was: string) => Promise<string | undefined>;
};
