import type { LinkProps } from "@/hooks/common/useRoute";
import { pageTitle } from "@/lib/documents/pageTitle";
import type { PageSummary } from "@/lib/documents/readDocument";
import type { PageItem } from "../type";

/** What is unusual about a page, in a few words; null when nothing is. */
function noteOf(page: PageSummary): string | null {
  const notes: string[] = [];
  if (page.hidden) notes.push("hidden");
  if (page.unreadable) notes.push("being written");
  else if (!page.built) notes.push(page.chartOnly ? "chart only, not built" : "not built");
  else if (page.chartOnly) notes.push("chart only");
  return notes.length === 0 ? null : notes.join(" · ");
}

/** The page list's items: each page with its title, picture, doubts and what is unusual about it. Only a built page
 * with areas has a picture to show. */
export function pageItems(pages: PageSummary[], current: number, pictureOf: (n: number) => string, linkOf: (n: number) => LinkProps): PageItem[] {
  return pages.map((page) => ({
    n: page.n,
    title: pageTitle(page.n, page.name),
    picture: page.built && !page.chartOnly && !page.unreadable ? pictureOf(page.n) : null,
    doubts: page.doubts,
    note: noteOf(page),
    current: page.n === current,
    link: linkOf(page.n),
  }));
}
