export type UseWrittenWords = {
  text: string;
  write: (text: string) => void;
  /** Whether the words can go in the draft: they aren't what is kept already. Nothing written takes the kept ones out. */
  canAdd: boolean;
  add: () => void;
  /** Whether leaving the field may add what it holds: the person changed it, and no words they haven't seen are replaced. */
  addsOnLeaving: boolean;
  /** What adding says: adding words, or changing those kept. */
  adds: string;
  /** The words in the draft that adding would replace, when the field hasn't started from them; else null. */
  replaces: string | null;
};
