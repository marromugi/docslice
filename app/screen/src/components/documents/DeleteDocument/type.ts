import type { Document } from "@/lib/documents/parseDocument";

export type DeleteDocumentProps = {
  document: Document;
  /** Called once the document is deleted, or the dialog is closed on a failure, which the list may not show yet. */
  onChanged: () => void;
};
