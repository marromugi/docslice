import type { LinkProps } from "@/hooks/common/useRoute";

/** One step back up the trail: what it is called, and the link to it. */
export type Crumb = { label: string; link: LinkProps };

export type BreadcrumbsProps = {
  /** The views above this one, the top first. */
  trail: Crumb[];
  /** What this view is called; null while it is not known yet. */
  current: string | null;
  /** Show the current view's name as the page's heading (h1). */
  heading?: boolean;
  className?: string;
};
