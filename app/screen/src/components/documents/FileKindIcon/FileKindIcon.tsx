import { FileIcon } from "@/components/ui/FileIcon";
import type { FileKindIconProps } from "./type";

/** The icon at the start of a document's name that says whether it is a spreadsheet or slides. */
export function FileKindIcon({ kind }: FileKindIconProps) {
  switch (kind) {
    case "xlsx":
      return <FileIcon shape="sheet" aria-label="Spreadsheet (.xlsx)" />;
    case "pptx":
      return <FileIcon shape="slide" aria-label="Slides (.pptx)" />;
    case "other":
      return <FileIcon shape="page" aria-label="Other file" />;
  }
}
