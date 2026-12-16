import type { ReadState } from "@/hooks/documents/useRead";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Page } from "@/lib/documents/readPage";
import type { At } from "@/lib/documents/reply";

export type PageViewProps = {
  page: ReadState<Page>;
  /** What the page is called. */
  title: string;
  /** How many areas and doubts the page has; null when unknown. */
  areas: number | null;
  doubts: number | null;
  /** The page's picture. */
  picture: string;
  /** The areas some doubt is about. */
  doubted: ReadonlySet<number>;
  selected: number | null;
  /** Selects an area by its number, or lets the selected one go with null. */
  onSelect: (area: number | null) => void;
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
    /** The page's boxes, each with the comment on it. */
    boxes: PageBox[];
    /** What it says to improve of the whole page; undefined when it says nothing. */
    words: string | undefined;
    /** How many times it was sent. */
    sends: number;
    /** Why the last change made on the page failed; null when it didn't. */
    pageSaveProblem: string | null;
  };
  /** Puts a box drawn on the page in the draft; resolves to whether the app took it. */
  onDraw: (at: At) => Promise<boolean>;
  /** Puts the page's box at index at another place; resolves to whether the app took it. */
  onReshape: (index: number, at: At) => Promise<boolean>;
  /** Puts what is written on the page's box at index in the draft; resolves to whether the app took it. */
  onComment: (index: number, said: string) => Promise<boolean>;
  /** Takes the page's box at index out of the draft. */
  onTakeOut: (index: number) => void;
  /** Puts what is written of the whole page in the draft; resolves to whether the app took it. */
  onWords: (said: string) => Promise<boolean>;
};
