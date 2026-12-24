import type { Tidy } from "@/lib/documents/tidies";
import type { Document } from "@/lib/documents/parseDocument";

export type DocumentTableProps = {
  documents: Document[];
  /** Every named folder, to move a document to. */
  folders: string[];
  /** Called once a document has moved to another folder or is deleted. */
  onChanged: () => void;
  /** Every tidying, the one started last first; undefined until they are read. */
  tidies: Tidy[] | undefined;
};
