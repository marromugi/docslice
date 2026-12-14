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
  /** What the box is linked to, as one of targets' values; "" when it is linked to nothing. */
  link: string;
  /** The page's other boxes in the draft and its areas, any of which the box can be linked to. */
  targets: Choice[];
  /** Links the box to one of targets by its value, or to nothing for any other value. */
  chooseLink: (value: string) => void;
  /** What the box is to what it is linked to: a note on it, or written apart and referred to from it. */
  as: "on" | "refer";
  /** Chooses refer by its value; any other value is on. */
  chooseAs: (value: string) => void;
};
