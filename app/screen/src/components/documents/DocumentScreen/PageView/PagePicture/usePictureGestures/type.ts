import type { FocusEvent, KeyboardEvent, MouseEvent, PointerEvent } from "react";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { At } from "@/lib/documents/reply";
import type { Link, Linking, Placed } from "@/lib/documents/linkLines";
import type { Target } from "@/lib/documents/targetAt";
import type { Point } from "./toAt";

export type PictureGestures = {
  /** The page's boxes, in the draft or last sent: notes on areas, and boxes a person drew. */
  boxes: readonly PageBox[];
  /** The page's areas that have a place on it, as fractions of the picture. */
  areas: readonly Target[];
  /** The picture has loaded, so its boxes and areas are placed on it. */
  loaded: boolean;
  /** The drawn box selected, by its place in the page's areas reply; null when none is. */
  selected: number | null;
  /** A new box can be drawn. */
  canDraw: boolean;
  /** The draft can be changed now. */
  canEdit: boolean;
  /** A box was drawn, at these fractions of the picture. */
  onDraw: (at: At) => void;
  /** The box at index was moved or resized to at; settles once the draft has it or refused it. */
  onReshape: (index: number, at: At) => Promise<unknown>;
  /** The box at index was linked to a box's letter or an area's number. */
  onLink: (index: number, to: string | number) => void;
  /** Selects the drawn box at index, or none. */
  onSelect: (index: number | null) => void;
  /** Takes the selected box out of the draft. */
  onTakeOut: () => void;
  /** The element that scrolls the picture, which a drag at its edge scrolls; null before it is placed. */
  scroller: () => HTMLElement | null;
  /** Zooms by factor, keeping the point of the picture at `at` on the screen where it is. */
  onZoom: (factor: number, at: Point) => void;
  /** Moves the picture on the screen by `by`. */
  onPan: (by: Point) => void;
};

export type UsePictureGestures = {
  /** The boxes a person drew, each where it is shown now: where it is being moved to, or where the draft has it. */
  placed: Placed[];
  /** The lines from linked boxes to what they are linked to. */
  links: Link[];
  /** The box being drawn; null when none is. */
  drawing: At | null;
  /** The link being dragged out of a box: from its centre to the pointer, and what it would go to there. */
  linking: Linking | null;
  /** The handlers of the picture with its frames and boxes, which every drag and key on it goes through. */
  stage: {
    onPointerDown: (event: PointerEvent<HTMLElement>) => void;
    onPointerMove: (event: PointerEvent<HTMLElement>) => void;
    onPointerUp: (event: PointerEvent<HTMLElement>) => void;
    onPointerCancel: (event: PointerEvent<HTMLElement>) => void;
    onClickCapture: (event: MouseEvent<HTMLElement>) => void;
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
    onKeyUp: (event: KeyboardEvent<HTMLElement>) => void;
    /** Focus leaving the picture saves a box moved by the keys whose key-up it won't see. */
    onBlur: (event: FocusEvent<HTMLElement>) => void;
  };
};
