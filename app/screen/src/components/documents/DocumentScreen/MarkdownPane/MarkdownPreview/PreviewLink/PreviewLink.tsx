import { leavesForTheWeb } from "./leavesForTheWeb";
import type { PreviewLinkProps } from "./type";

/** The URL of this screen at the element a footnote link points to, whose id rehype-sanitize prefixed. It is whole
 * because the server's <base> would take a bare #fragment to the first screen. */
function onThisScreen(fragment: string): string {
  const url = new URL(window.location.href);
  url.hash = `user-content-${fragment.slice(1)}`;
  return url.href;
}

/** A link in page.md: one to the web or to mail opens in a new tab, and one between a footnote and its mark moves within
 * the page; any other is shown as its text. */
export function PreviewLink({ href, children, node, id, "aria-label": label, "aria-describedby": describedBy }: PreviewLinkProps) {
  const footnote = node?.properties.dataFootnoteRef !== undefined || node?.properties.dataFootnoteBackref !== undefined;
  if (footnote && href !== undefined && /^#fn(ref)?-/.test(href)) {
    return (
      <a href={onThisScreen(href)} id={id} aria-label={label} aria-describedby={describedBy}>
        {children}
      </a>
    );
  }
  return href !== undefined && leavesForTheWeb(href) ? (
    <a href={href} target="_blank" rel="noreferrer">
      {children}
    </a>
  ) : (
    <span>{children}</span>
  );
}
