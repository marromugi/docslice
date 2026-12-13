import type { KeyboardEvent } from "react";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { At, DrawnBox } from "@/lib/documents/reply";

export type UsePageView = {
  /** The boxes a person drew on the page that the draft holds. */
  drawn: PageBox[];
  /** The letter the next box drawn gets. */
  letter: string;
  /** The page holds as many boxes as a reply takes: no more can be drawn. */
  full: boolean;
  /** The pointer draws a box on the picture. */
  drawing: boolean;
  /** The box drawn and waiting for its kind and note; null when there is none. */
  pending: At | null;
  /** The drawn box selected; null when none is. */
  selected: PageBox | null;
  /** Starts drawing, or stops it; either drops a box waiting and the selection. */
  toggleDrawing: () => void;
  /** A box was drawn: it waits for its kind and note. */
  onDrawn: (at: At) => void;
  /** Stops drawing, and drops the box waiting. */
  cancel: () => void;
  /** Puts the box waiting in the draft, as box; it stops waiting once the app has taken it. */
  add: (box: DrawnBox) => void;
  /** Selects the drawn box at index in the page's areas reply, or unselects it when it is selected. */
  select: (index: number) => void;
  /** Takes the selected box out of the draft. */
  takeOut: () => void;
  /** Escape stops drawing and drops the box waiting. */
  onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
};
