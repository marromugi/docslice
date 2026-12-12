import { leavesForTheWeb } from "./leavesForTheWeb";
import type { PreviewLinkProps } from "./type";

/** A link in page.md: one to the web or to mail opens in a new tab; any other is shown as its text. */
export function PreviewLink({ href, children }: PreviewLinkProps) {
  return href !== undefined && leavesForTheWeb(href) ? (
    <a href={href} target="_blank" rel="noreferrer">
      {children}
    </a>
  ) : (
    <span>{children}</span>
  );
}
