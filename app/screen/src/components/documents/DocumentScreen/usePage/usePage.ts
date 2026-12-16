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
  const key = `${String(id)}/${String(n)}`;
  const [edited, setEdited] = useState<ReadonlyMap<string, Page>>(new Map());
  // A page shown anew is read anew, which tells more than the answer to an edit made before.
  const [shownKey, setShownKey] = useState(key);
  if (shownKey !== key) {
    setShownKey(key);
    setEdited(new Map([...edited].filter(([k]) => k !== key)));
  }
  const edit = async (markdown: string, was: string) => {
    const written = await editPage(id, n, markdown, was);
    if (!written.ok) return writeFailureMessage(written, "save page.md");
    setEdited((before) => new Map(before).set(key, written.value));
    return undefined;
  };
  const answered = edited.get(key);
  return { page: answered === undefined ? first : { status: "loaded", value: answered }, edit };
}
