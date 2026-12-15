import type { KeyboardEvent } from "react";

/** One choice of a list, as the list shows it. */
export type Choice = { value: string; label: string };

export type UseBoxInspector = {
  /** Every kind a drawn box can have. */
  kinds: Choice[];
  /** The note as it is being written. */
  said: string;
  write: (said: string) => void;
  /** Puts the note written in the draft, when it differs from the one there. */
  keep: () => void;
  /** Enter, unless with Shift or while composing, keeps the note instead of starting a line. */
  onNoteKeyDown: (event: KeyboardEvent<HTMLTextAreaElement>) => void;
  /** How the box's text is to be laid out, as it is being written, kept as the note is. */
  layout: string;
  writeLayout: (words: string) => void;
  keepLayout: () => void;
  onLayoutKeyDown: (event: KeyboardEvent<HTMLTextAreaElement>) => void;
  /** What the box is linked to, as one of targets' values; "" when it is linked to nothing. */
  link: string;
  /** The page's other boxes and its areas, any of which the box can be linked to. */
  targets: Choice[];
  /** Links the box to one of targets by its value, or to nothing for "". */
  chooseLink: (value: string) => void;
  /** What the box is to what it is linked to: a note on it, or written apart and referred to from it. */
  as: "on" | "refer";
  /** Chooses on or refer by its value. */
  chooseAs: (value: string) => void;
};
