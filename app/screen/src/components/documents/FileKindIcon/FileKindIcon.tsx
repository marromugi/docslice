import { FileIcon } from "@/components/ui/FileIcon";
import type { FileKindIconProps } from "./type";

/** The icon at the start of a document's name that says whether it is a spreadsheet, slides or a text. */
export function FileKindIcon({ kind }: FileKindIconProps) {
  switch (kind) {
    case "xlsx":
      return <FileIcon shape="sheet" aria-label="Spreadsheet (.xlsx)" />;
    case "pptx":
      return <FileIcon shape="slide" aria-label="Slides (.pptx)" />;
    case "docx":
      return <FileIcon shape="text" aria-label="Text document (.docx)" />;
    case "other":
      return <FileIcon shape="page" aria-label="Other file" />;
  }
}
