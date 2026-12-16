import type { RefCallback } from "react";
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
  /** The page's boxes in the draft. */
  boxes: PageBox[];
  /** The selected drawn box, by its place among the page's boxes; null when none is. */
  selectedBox: number | null;
  /** Selects a drawn box, by its place among the page's boxes, or none. */
  onSelectBox: (index: number | null) => void;
  /** A new box can be drawn. */
  canDraw: boolean;
  /** The draft can be changed now. */
  canEdit: boolean;
  /** A box was drawn, at these fractions of the picture. */
  onDraw: (at: At) => void;
  /** The box at index was moved or resized to at; settles once the draft has it or refused it. */
  onReshape: (index: number, at: At) => Promise<unknown>;
  /** Takes the selected box out of the draft. */
  onTakeOut: () => void;
  /** How wide the picture is drawn, as a share of the pane's width. */
  scale: number;
  /** The ref of the picture with its frames and boxes. */
  stageRef: RefCallback<HTMLDivElement>;
  /** The element that scrolls the picture, which a drag at its edge scrolls; null before it is placed. */
  scroller: () => HTMLElement | null;
  /** Zooms by factor, keeping the point of the picture at `at` on the screen where it is. */
  onZoom: (factor: number, at: { x: number; y: number }) => void;
  /** Moves the picture on the screen by `by`. */
  onPan: (by: { x: number; y: number }) => void;
};
