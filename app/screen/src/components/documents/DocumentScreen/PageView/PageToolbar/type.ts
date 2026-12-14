import type { ReactNode } from "react";

export type PageToolbarProps = {
  title: string;
  /** How many areas and doubts the page has; null when unknown. */
  areas: number | null;
  doubts: number | null;
  /** What can be done on the page as a whole, after them. */
  children?: ReactNode;
};
