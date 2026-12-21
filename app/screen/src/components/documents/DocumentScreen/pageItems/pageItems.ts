import type { LinkProps } from "@/hooks/common/useRoute";
import { pageTitle } from "@/lib/documents/pageTitle";
import { pictureUrl } from "@/lib/documents/pictureUrl";
import type { PageSummary } from "@/lib/documents/readDocument";
import type { PageItem } from "../PageList";

/** The pages of the document with id as its list shows them, current being the one shown. */
export function pageItems(id: number, pages: PageSummary[], current: number, link: (n: number) => LinkProps): PageItem[] {
  return pages.map((page) => {
    const { n, hidden, written, drafts, questions } = page;
    const left = (hidden || page.left) && !written;
    const blank = page.left && !hidden && !written;
    const notes = [hidden ? "Hidden in the file" : "", blank ? "Nothing on it to write" : "", written || left ? "" : "Not written", drafts > 0 ? `${String(drafts)} comment${drafts > 1 ? "s" : ""}` : ""].filter((note) => note !== "");
    return { n, title: pageTitle(page), picture: pictureUrl(id, n), current: n === current, link: link(n), note: notes.length > 0 ? notes.join(" · ") : null, questions, left };
  });
}
