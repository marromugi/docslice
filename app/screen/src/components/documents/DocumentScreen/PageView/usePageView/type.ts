import type { UseWrittenWords } from "@/hooks/documents/useWrittenWords";
import type { ReadState } from "@/hooks/documents/useRead";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area, Page } from "@/lib/documents/readPage";
import type { At, DrawnBox } from "@/lib/documents/reply";

export type PageViewBoxes = {
  /** The page's boxes, in the draft or last sent, notes on areas among them. */
  boxes: readonly PageBox[];
  /** What a person wrote of the whole page, in the draft or last sent; undefined when nothing is. */
  words: string | undefined;
  /** The selected area, by its number; null when none is. */
  selectedArea: number | null;
  /** The kind the page's boxes give each area they are on, by the area's number. */
  areaKinds: ReadonlyMap<number, string>;
  drafts: {
    /** The draft is read. */
    loaded: boolean;
    /** It can be changed now. */
    ready: boolean;
  };
  /** The page, as it is read. */
  page: ReadState<Page>;
  onDraw: (box: DrawnBox) => Promise<boolean>;
  onChange: (index: number, box: DrawnBox) => Promise<boolean>;
  onTakeOut: (index: number) => void;
  onWords: (said: string) => Promise<boolean>;
  onAreaKind: (area: number, kind: string) => Promise<boolean>;
  onTakeBackBoxes: () => Promise<boolean>;
};

/** A page build has run on. */
export type BuiltPage = Extract<Page, { state: "built" }>;

export type UsePageView = {
  /** The page once it is read and built; undefined before, and for a page that isn't. */
  built: BuiltPage | undefined;
  /** A new box can be drawn: the page has fewer boxes than a reply takes. */
  canDraw: boolean;
  /** The page's boxes can be changed now. */
  canEdit: boolean;
  /** What the bar over the page says can be done on the picture; null when nothing can. */
  hint: string | null;
  /** The drawn box selected; null when none is. */
  selected: PageBox | null;
  /** The selected area, to give another kind while no drawn box is selected: the kind the page's boxes give it, its own
   * when none does, whether another area is at its very place, and whether it can be given one now; null when no area a
   * box can be put over is selected. */
  area: { area: Area; kind: string; shared: boolean; disabled: boolean } | null;
  /** Gives the selected area kind in the draft. */
  setAreaKind: (kind: string) => void;
  /** Selects the drawn box at index in the page's areas reply, or none. */
  select: (index: number | null) => void;
  /** Puts a box drawn at at in the draft, its kind left open (?) and nothing written, and selects it once the app has
   * taken it, unless the person has gone to write of the whole page meanwhile. */
  draw: (at: At) => void;
  /** Moves or resizes the box at index to at; settles once the app has taken it or refused it. */
  reshape: (index: number, at: At) => Promise<boolean>;
  /** Links the box at index to a box's letter or an area's number, as a note on it unless it was linked as referred
   * to from something. */
  link: (index: number, to: string | number) => void;
  /** Takes the link off the box at index. */
  unlink: (index: number) => void;
  /** Changes the selected box's kind, what is written of it, or what it is to what it is linked to. */
  setKind: (kind: string) => void;
  setSaid: (said: string) => void;
  /** Changes how the selected box's text is to be laid out; with nothing but white space, nothing is asked. */
  setLayout: (words: string) => void;
  setAs: (as: "on" | "refer") => void;
  /** Links the selected box to a box's letter or an area's number, or to nothing. */
  linkSelected: (to: string | number | null) => void;
  /** Takes the selected box out of the draft. */
  takeOut: () => void;
  /** What is being written of the whole page. */
  words: UseWrittenWords;
  /** The person goes to the field those words are written in. */
  enterWords: () => void;
  /** Takes back every one of the page's boxes. */
  takeBackBoxes: () => void;
};
