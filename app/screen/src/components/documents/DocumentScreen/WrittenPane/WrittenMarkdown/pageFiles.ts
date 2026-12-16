import { createContext, useContext } from "react";

/** The URL of a file in the page's folder, given its path there. */
export type PageFiles = (path: string) => string;

/** Where a document finds the files beside it; none outside a page. */
export const PageFilesContext = createContext<PageFiles | null>(null);

/** The URL of the file a document links to as link, percent-encoded as Markdown hands it over; null for a link that
 * leaves the page's folder. */
export function usePageFile(link: string | undefined): string | null {
  const files = useContext(PageFilesContext);
  if (files === null || link === undefined) return null;
  let path: string;
  try {
    path = decodeURIComponent(link);
  } catch (error) {
    if (error instanceof URIError) return null;
    throw error;
  }
  const parts = path.replace(/^\.\//, "").split("/");
  return /[\\:?#]/.test(path) || parts.some((part) => part === "" || part.startsWith(".")) ? null : files(parts.join("/"));
}
