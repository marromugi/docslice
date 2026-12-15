import type { ReadState } from "@/hooks/documents/useRead";
import type { Shown } from "@/lib/documents/draftItems";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Page } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

export type PageViewProps = {
  page: ReadState<Page>;
  /** What the page is called. */
  title: string;
  /** How many areas and doubts the page has; null when unknown. */
  areas: number | null;
  doubts: number | null;
  /** The page's picture. */
  picture: string;
  /** The document is slides: the one whose areas a box can ask a layout of. */
  slides: boolean;
  /** The areas some doubt is about. */
  doubted: ReadonlySet<number>;
  selected: number | null;
  /** Selects an area by its number, or lets the selected one go with null. */
  onSelect: (area: number | null) => void;
  /** The selected area, with the box a note on it is put as; null when none is. */
  selectedArea: Shown["areas"][number] | null;
  /** The note that stands on each of the page's areas, by the area's number. */
  notes: ReadonlyMap<number, string>;
  /** Puts a note on an area in the draft; resolves to whether the draft took it. */
  onNote: (on: Shown["areas"][number], said: string) => Promise<boolean>;
  /** The page's boxes, in the draft or last sent: notes on its areas, and boxes a person drew. */
  boxes: PageBox[];
  /** What a person wrote of the whole page, in the draft or last sent; undefined when nothing is. */
  words: string | undefined;
  /** The kind the page's boxes give each area they are on, by the area's number. */
  areaKinds: ReadonlyMap<number, string>;
  /** The draft, as useFeedbackDrafts gives it. */
  drafts: {
    /** It is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
    /** Why the last change made on the page failed; null when it didn't. */
    pageSaveProblem: string | null;
  };
  /** Puts a box drawn on the page in the draft; resolves to whether the app took it. */
  onDraw: (box: DrawnBox) => Promise<boolean>;
  /** Puts box in place of the page's box at index in its areas reply; resolves to whether the app took it. */
  onChange: (index: number, box: DrawnBox) => Promise<boolean>;
  /** Takes the page's box at index in its areas reply out of the draft. */
  onTakeOut: (index: number) => void;
  /** Puts what is written of the whole page in the draft; resolves to whether the app took it. */
  onWords: (said: string) => Promise<boolean>;
  /** Gives the area numbered area a kind in the draft; resolves to whether the app took it. */
  onAreaKind: (area: number, kind: string) => Promise<boolean>;
  /** Takes back every one of the page's boxes; resolves to whether the app took it. */
  onTakeBackBoxes: () => Promise<boolean>;
};
