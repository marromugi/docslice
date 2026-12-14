import type { ReactNode } from "react";

export type BoxBarProps = {
  /** What can be done on the picture now, said under the bar's controls. */
  hint: string;
  /** The selected box's controls, or what is written of the whole page when no box is selected. */
  children: ReactNode;
};
