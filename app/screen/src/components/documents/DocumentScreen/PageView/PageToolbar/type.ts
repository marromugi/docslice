import type { ReactNode } from "react";

export type PageToolbarProps = {
  title: string;
  /** What can be done on the page as a whole, after its name. */
  children?: ReactNode;
};
