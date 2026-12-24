import type { ReactNode } from "react";
import type { Editing } from "../useEditing";
import type { PageFiles } from "./WrittenMarkdown/pageFiles";

/** The tabs over a page's document. */
export type Shown = "markdown" | "preview" | "comments";

export type WrittenPaneProps = {
  /** The tab in view, kept by the screen so that moving to another page leaves it. */
  shown: Shown;
  onShow: (next: Shown) => void;
  /** Where the files beside the document are. */
  files: PageFiles;
  /** The document while it is edited by hand. */
  editing: Editing;
  /** Shown in place of a document not written yet, above what is said of the page. */
  children: ReactNode;
};
