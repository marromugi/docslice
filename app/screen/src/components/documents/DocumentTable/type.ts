import type { Document } from "@/lib/documents/parseDocument";

export type DocumentTableProps = {
  documents: Document[];
  /** Every named folder, to move a document to. */
  folders: string[];
  /** Called once a document has moved to another folder or is deleted. */
  onChanged: () => void;
};
