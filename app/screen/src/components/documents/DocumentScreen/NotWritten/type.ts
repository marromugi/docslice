import type { DocumentPages } from "@/lib/documents/readDocument";

export type NotWrittenProps = Pick<DocumentPages, "document" | "progress"> & {
  /** Why the page is left out of the document: it is hidden in the file, or Claude found nothing on it to write. */
  left?: "hidden" | "blank";
};
