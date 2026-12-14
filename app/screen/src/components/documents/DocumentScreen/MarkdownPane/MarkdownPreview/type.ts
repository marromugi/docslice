import type { PageFiles } from "./PreviewPicture";

export type MarkdownPreviewProps = {
  markdown: string;
  /** Where the pictures beside page.md are; without it, every picture is shown by its name. */
  files?: PageFiles;
};
