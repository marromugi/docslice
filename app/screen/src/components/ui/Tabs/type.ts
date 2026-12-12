import type { ReactNode } from "react";

export type TabsProps<T extends string> = {
  tabs: readonly { value: T; label: string; /** A number shown beside the label, such as how many items the tab holds. */ count?: number }[];
  value: T;
  onChange: (value: T) => void;
  /** What the tabs are about, read out before them. */
  "aria-label": string;
  /** The selected tab's content. */
  children: ReactNode;
  className?: string;
};
