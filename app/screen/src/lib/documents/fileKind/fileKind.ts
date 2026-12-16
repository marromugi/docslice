import type { Document } from "@/lib/documents/parseDocument";

/** What a document is, as its file name's extension says: an .xlsx, a .pptx, a .docx, or anything else. */
export type FileKind = "xlsx" | "pptx" | "docx" | "other";

/** Reads the kind from the extension of file, or of name when the app holds no copy of the file. Case is ignored, as
 * the app ignores it when it takes an upload. */
export function fileKind({ file, name }: Pick<Document, "file" | "name">): FileKind {
  const path = file === "" ? name : file;
  const dot = path.lastIndexOf(".");
  if (dot === -1) return "other";
  const ext = path.slice(dot + 1).toLowerCase();
  if (ext === "xlsx" || ext === "pptx" || ext === "docx") return ext;
  return "other";
}
