import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Area } from "@/lib/documents/readPage";
import type { At } from "@/lib/documents/reply";

export type PagePictureProps = {
  /** The page's picture, without areas drawn on it. */
  src: string;
  /** The page's width and height, in the units of each area's box. */
  size: [width: number, height: number];
  areas: Area[];
  /** The areas some doubt is about. */
  doubted: ReadonlySet<number>;
  selected: number | null;
  onSelect: (area: number) => void;
  /** The boxes a person drew on the page that the draft holds. */
  drawn: PageBox[];
  /** The selected drawn box, by its place in the page's areas reply; null when none is. */
  selectedBox: number | null;
  onSelectBox: (index: number) => void;
  /** A box is being drawn: the pointer draws on the picture. */
  drawing: boolean;
  /** A box drawn and waiting for its kind and note; null when there is none. */
  pending: At | null;
  /** A box was drawn, at these fractions of the picture. */
  onDrawn: (at: At) => void;
};
