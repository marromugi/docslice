import type { Area } from "@/lib/documents/readPage";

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
};
