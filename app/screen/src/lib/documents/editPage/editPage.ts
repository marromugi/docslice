import { type Page, parsePage } from "@/lib/documents/readPage";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Puts markdown in place of page n's page.md, when that is still the one whose markdownMark is was, and gives the page
 * as it then is. */
export function editPage(id: number, n: number, markdown: string, was: string): Promise<Written<Page>> {
  return writeJson(`api/documents/${String(id)}/pages/${String(n)}/markdown`, "PUT", { markdown, was }, parsePage);
}
