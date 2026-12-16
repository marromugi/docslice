import type { ReactNode } from "react";
import type { PageFiles } from "./WrittenMarkdown/pageFiles";

export type WrittenPaneProps = {
  /** Where the files beside the document are. */
  files: PageFiles;
  /** Shown in place of a document not written yet. */
  children: ReactNode;
};
