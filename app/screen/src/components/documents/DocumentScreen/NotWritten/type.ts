import type { DocumentPages } from "@/lib/documents/readDocument";

export type NotWrittenProps = Pick<DocumentPages, "document" | "progress"> & {
  /** The page is hidden in the file, and so left out. */
  left?: boolean;
};
