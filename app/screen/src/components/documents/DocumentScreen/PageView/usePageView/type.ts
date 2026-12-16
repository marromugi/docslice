import type { PageViewProps } from "@/components/documents/DocumentScreen/PageView/type";
import type { UseWrittenWords } from "@/hooks/documents/useWrittenWords";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Page } from "@/lib/documents/readPage";
import type { At } from "@/lib/documents/reply";

export type PageViewBoxes = Pick<PageViewProps, "page" | "drafts" | "onDraw" | "onReshape" | "onComment" | "onTakeOut" | "onWords">;

/** A page build has run on. */
export type BuiltPage = Extract<Page, { state: "built" }>;

export type UsePageView = {
  /** The page once it is read and built; undefined before, and for a page that isn't. */
  built: BuiltPage | undefined;
  /** A new box can be drawn: the page has fewer boxes than a reply takes. */
  canDraw: boolean;
  /** The page's boxes can be changed now. */
  canEdit: boolean;
  /** What the bar over the page says to do; null when nothing can be written of the page. */
  hint: string | null;
  /** The drawn box selected; null when none is. */
  selected: PageBox | null;
  /** Selects the drawn box at index among the page's boxes, or none. */
  select: (index: number | null) => void;
  /** Puts a box drawn at at in the draft, and selects it once the app has taken it, unless the person has gone to write of
   * the whole page meanwhile. */
  draw: (at: At) => void;
  /** Moves or resizes the box at index to at; settles once the app has taken it or refused it. */
  reshape: (index: number, at: At) => Promise<boolean>;
  /** Takes the selected box out of the draft. */
  takeOut: () => void;
  /** What is being written of the whole page. */
  words: UseWrittenWords;
  /** The person goes to the field those words are written in. */
  enterWords: () => void;
  /** Puts the words in the draft when the person wrote them and it doesn't hold them yet, as they leave the field. */
  keepWords: () => void;
  /** What is being written on the selected box; null when none is. */
  comment: (Omit<UseWrittenWords, "addsOnLeaving"> & {
    /** The box was just drawn: the person goes on to write on it. */
    begun: boolean;
    /** Puts what is written in the draft when it isn't there yet, as the person leaves the field. */
    keep: () => void;
  }) | null;
};
