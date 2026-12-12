import type { Document } from "@/lib/documents/parseDocument";

/** What a document is, as its file name's extension says: an .xlsx, a .pptx, or anything else. */
export type FileKind = "xlsx" | "pptx" | "other";

/** Reads the kind from the extension of file, or of name when the app holds no copy of the file. Case is ignored, as
 * the app ignores it when it takes an upload. */
export function fileKind({ file, name }: Pick<Document, "file" | "name">): FileKind {
  const path = file === "" ? name : file;
  const base = path.slice(path.lastIndexOf("/") + 1);
  const dot = base.lastIndexOf(".");
  if (dot === -1) return "other";
  const ext = base.slice(dot + 1).toLowerCase();
  if (ext === "xlsx" || ext === "pptx") return ext;
  return "other";
}
