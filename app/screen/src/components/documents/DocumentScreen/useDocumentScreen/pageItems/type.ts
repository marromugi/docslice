import type { LinkProps } from "@/hooks/common/useRoute";

/** One page as the page list shows it. */
export type PageItem = {
  n: number;
  title: string;
  /** The page's picture; null when it has none to show. */
  picture: string | null;
  /** How many doubts the page has; null when unknown. */
  doubts: number | null;
  /** What is unusual about the page, such as not being built; null when nothing is. */
  note: string | null;
  current: boolean;
  link: LinkProps;
};
