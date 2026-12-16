import type { ReactNode } from "react";

export type BoxBarProps = {
  /** What to do now, said under the bar's controls. */
  hint: string;
  /** The field for the whole page, or the selected box's. */
  children: ReactNode;
};
