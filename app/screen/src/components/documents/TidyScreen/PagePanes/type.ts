import type { TidyPlace } from "@/lib/documents/tidies";

export type PagePanesProps = {
  place: TidyPlace;
  /** The document's name. */
  name: string;
  /** A few lines as the proposal would make them, in Markdown, empty when none came; null when there is none to show. */
  made: string | null;
};
