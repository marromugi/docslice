/** What a box is to another box or area: a note on it, referred to from it, or nothing. */
export type Relation = "" | "on" | "refer";

/** One choice of a list, as the list shows it. */
export type Choice = { value: string; label: string };

export type UseDrawnBoxForm = {
  kind: string;
  /** Every kind a drawn box can have. */
  kinds: Choice[];
  chooseKind: (kind: string) => void;
  /** The note being written. */
  said: string;
  write: (said: string) => void;
  as: Relation;
  /** Chooses the relation by its value, on or refer; any other value is none. */
  chooseAs: (as: string) => void;
  /** The other end of the relation, as one of others' values; "" when none is chosen. */
  other: string;
  /** The page's boxes in the draft and its areas, any of which can be the other end. */
  others: Choice[];
  chooseOther: (value: string) => void;
  /** A relation, when there is one, has its other end. */
  canAdd: boolean;
  /** Puts the box in the draft. */
  add: () => void;
};
