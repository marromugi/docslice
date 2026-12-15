import type { Document } from "@/lib/documents/parseDocument";

export type UploadBoxProps = {
  /** Called once the app has added a document, created true, or found it already there, created false. */
  onAdded: (document: Document, created: boolean) => void;
};
