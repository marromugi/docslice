import type { SourceLine, UseLineComments } from "@/components/documents/DocumentScreen/MarkdownPane/useLineComments";

export type MarkdownSourceProps = {
  lines: SourceLine[];
  /** Lines can't be chosen: the draft isn't read. */
  disabled: boolean;
} & Pick<UseLineComments, "choose" | "extend" | "press" | "moveOnto">;
