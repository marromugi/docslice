import type { MouseEvent } from "react";
import { useSyncExternalStore } from "react";
import { parseRoute, pathOf, type View } from "@/lib/ui/routes";
import type { LinkProps, UseRoute } from "./type";

/** Sent on window when a link moved to another URL with pushState, which fires no event of its own. */
const moved = "docslice:moved";

function subscribe(onChange: () => void): () => void {
  window.addEventListener("popstate", onChange);
  window.addEventListener(moved, onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
    window.removeEventListener(moved, onChange);
  };
}

function currentUrl(): string {
  return window.location.href;
}

/** Reports whether a click on a link is a plain left click, the one a page may handle itself; any other (a new tab,
 * a new window, a download) is left to the browser. */
function plainClick(event: MouseEvent<HTMLAnchorElement>): boolean {
  return event.button === 0 && !event.defaultPrevented && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
}

/** The view the current URL shows, kept current as the URL changes, and links that move to another view. */
export function useRoute(): UseRoute {
  const url = new URL(useSyncExternalStore(subscribe, currentUrl));
  const { root, view } = parseRoute(url.pathname, url.search);
  const go = (to: View, replace = false) => {
    const href = pathOf(root, to);
    if (replace) window.history.replaceState(null, "", href);
    else window.history.pushState(null, "", href);
    window.dispatchEvent(new Event(moved));
  };
  const link = (to: View): LinkProps => ({
    href: pathOf(root, to),
    onClick: (event) => {
      if (!plainClick(event)) return;
      event.preventDefault();
      go(to);
    },
  });
  return { view, link, go };
}
