export type UseDoubtCard = {
  /** The answers offered as buttons; pressed is the one the draft holds. */
  answers: { key: string; label: string; pressed: boolean; choose: () => void }[];
  /** The kinds the area can be made, when the doubt takes that; empty otherwise. */
  kinds: { value: string; label: string }[];
  /** The kind the draft holds, by its value; "" when it holds none. */
  kind: string;
  chooseKind: (value: string) => void;
  /** The note being written beside the doubt. */
  text: string;
  write: (text: string) => void;
  /** Whether the note can go in the draft: something is written, and it isn't what the draft holds already. */
  canKeep: boolean;
  keep: () => void;
  /** What the draft holds for the doubt, in words; null when nothing. */
  drafted: string | null;
};
