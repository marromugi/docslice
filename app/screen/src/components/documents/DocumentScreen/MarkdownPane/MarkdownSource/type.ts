import type { Lines } from "@/lib/documents/readPage";

export type MarkdownSourceProps = {
  markdown: string;
  /** The lines to mark; null for none. */
  lines: Lines | null;
};
