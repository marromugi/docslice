import type { PageFiles } from "./MarkdownPreview/PreviewPicture";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Page } from "@/lib/documents/readPage";
import type { Piece, WordsLines } from "@/lib/documents/reply";

export type MarkdownPaneProps = {
  /** The page's number. */
  n: number;
  page: ReadState<Page>;
  /** Where the pictures beside page.md are. */
  files: PageFiles;
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
    /** The comments it holds on lines of this page.md. */
    lines: WordsLines[];
    /** Why the last change to them failed; null when it didn't. */
    linesSaveProblem: string | null;
  };
  /** Puts what is written on a piece of page.md in the draft, nothing written taking it out; resolves to whether the app
   * took it. */
  onSayOfLines: (piece: Piece, said: string) => Promise<boolean>;
  /** Puts markdown in place of page.md, edited from the one whose markdownMark is was; resolves to why it couldn't, or
   * undefined when it did. */
  onSave: (markdown: string, was: string) => Promise<string | undefined>;
};
