import type { MouseEvent } from "react";
import type { View } from "@/lib/ui/routes";

/** What an <a> needs to show a view: its URL, and a click handler that shows it without loading the page again. */
export type LinkProps = { href: string; onClick: (event: MouseEvent<HTMLAnchorElement>) => void };

export type UseRoute = {
  /** The view the current URL shows. */
  view: View;
  link: (view: View) => LinkProps;
  /** Shows view, in place of the current URL in the history when replace is true. */
  go: (view: View, replace?: boolean) => void;
};
