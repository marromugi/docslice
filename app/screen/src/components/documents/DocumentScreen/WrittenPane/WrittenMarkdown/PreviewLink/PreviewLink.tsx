import { usePageFile } from "../pageFiles";
import { FramedPage } from "./FramedPage";
import { leavesForTheWeb } from "./leavesForTheWeb";
import type { PreviewLinkProps } from "./type";

/** A link in a document: one to the web or to mail opens in a new tab, one to an HTML file in the page's folder is
 * shown as that page, and any other, which would leave this screen, as its text. */
export function PreviewLink({ href, children, title }: PreviewLinkProps) {
  const url = usePageFile(href);
  if (href !== undefined && leavesForTheWeb(href)) {
    return (
      <a href={href} target="_blank" rel="noreferrer">
        {children}
      </a>
    );
  }
  return url !== null && /\.html?$/i.test(url) ? <FramedPage url={url} title={title ?? "A part of the page"} /> : <span>{children}</span>;
}
