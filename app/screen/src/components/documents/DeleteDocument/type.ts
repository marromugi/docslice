import type { Document } from "@/lib/documents/parseDocument";

export type DeleteDocumentProps = {
  document: Document;
  /** Called once the document is deleted. */
  onDeleted: () => void;
};
