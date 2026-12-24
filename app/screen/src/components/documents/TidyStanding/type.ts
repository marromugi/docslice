import type { StartTidyProps } from "@/components/documents/StartTidy/type";
import type { Tidy } from "@/lib/documents/tidies";

export type TidyStandingProps = Omit<StartTidyProps, "label"> & {
  /** What the button to start says while nothing is under way. */
  start: string;
  /** The last tidying of it; undefined when there was none. */
  tidy: Tidy | undefined;
  /** Counts the proposals for this document alone. */
  document?: number;
};
