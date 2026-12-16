import type { ReactNode } from "react";
import type { ExtraProps } from "react-markdown";

/** A block as blocks() makes it. */
export type BlockProps = ExtraProps & {
  children?: ReactNode;
  /** Its lines, from 1. */
  "data-from"?: number;
  "data-to"?: number;
  /** The lines it answers for: with those before it when it is the first, and those up to the next. */
  "data-start"?: number;
  "data-end"?: number;
  /** What it is, for a person: paragraph, table, chart. */
  "data-what"?: string;
};
