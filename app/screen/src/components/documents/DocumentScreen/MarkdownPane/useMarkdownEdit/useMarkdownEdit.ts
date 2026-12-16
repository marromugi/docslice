import { useState } from "react";
import type { Page } from "@/lib/documents/readPage";
import type { MarkdownPaneProps } from "../type";

type Edit = { text: string; was: string; saving: boolean; problem: string | null };

export type UseMarkdownEdit = {
  /** What is being written in place of the shown page's page.md; null while it isn't edited. */
  edit: Edit | null;
  /** Begins to edit; null when the page has no page.md to edit. */
  begin: (() => void) | null;
  write: (text: string) => void;
  cancel: () => void;
  save: () => void;
};

/** The page.md being edited, page by page: what was written on one page is still there after showing another. */
export function useMarkdownEdit(n: number, page: Page | undefined, onSave: MarkdownPaneProps["onSave"]): UseMarkdownEdit {
  const [edits, setEdits] = useState<ReadonlyMap<number, Edit>>(new Map());
  const put = (edit: Edit | null) => {
    setEdits((before) => {
      const after = new Map(before);
      if (edit === null) after.delete(n);
      else after.set(n, edit);
      return after;
    });
  };
  const edit = edits.get(n) ?? null;
  const text = page?.markdown ?? null;
  const was = page?.markdownMark ?? null;
  return {
    edit,
    begin:
      text === null || was === null
        ? null
        : () => {
            put({ text, was, saving: false, problem: null });
          },
    write: (written) => {
      if (edit !== null) put({ ...edit, text: written });
    },
    cancel: () => {
      put(null);
    },
    save: () => {
      if (edit === null || edit.saving) return;
      put({ ...edit, saving: true, problem: null });
      void onSave(edit.text, edit.was).then((problem) => {
        put(problem === undefined ? null : { ...edit, saving: false, problem });
      });
    },
  };
}
