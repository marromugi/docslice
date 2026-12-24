import type { TidyPlace } from "@/lib/documents/tidies";

export type PagePanesProps = {
  tidy: number;
  place: TidyPlace;
  /** The document's name. */
  name: string;
};
