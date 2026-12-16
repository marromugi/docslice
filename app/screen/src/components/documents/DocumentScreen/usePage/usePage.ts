import { useCallback, useState } from "react";
import { type ReadState, useRead } from "@/hooks/documents/useRead";
import { editPage } from "@/lib/documents/editPage";
import { type Page, readPage } from "@/lib/documents/readPage";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";

export type UsePage = {
  page: ReadState<Page>;
  /** Puts markdown in place of the page's page.md, edited from the one whose markdownMark is was. Resolves to why it
   * couldn't, in words for people, or undefined when it did. */
  edit: (markdown: string, was: string) => Promise<string | undefined>;
};

/** Page n of the document with id, read from the app, and the page as the app answered the last edit of it. */
export function usePage(id: number, n: number): UsePage {
  const read = useCallback((signal: AbortSignal) => readPage(id, n, signal), [id, n]);
  const first = useRead(read);
  const [edited, setEdited] = useState<{ read: typeof read; page: Page } | null>(null);
  const edit = async (markdown: string, was: string) => {
    const written = await editPage(id, n, markdown, was);
    if (!written.ok) return writeFailureMessage(written, "save page.md");
    setEdited({ read, page: written.value });
    return undefined;
  };
  // An edit answered after the screen moved to another page is of the page before: that page is read again when shown.
  return { page: edited !== null && edited.read === read ? { status: "loaded", value: edited.page } : first, edit };
}
