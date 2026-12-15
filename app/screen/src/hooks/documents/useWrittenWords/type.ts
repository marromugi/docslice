export type UseWrittenWords = {
  text: string;
  write: (text: string) => void;
  /** Whether the words can go in the draft: something is written, and it isn't what is kept already. */
  canAdd: boolean;
  add: () => void;
  /** What adding says: adding words, or changing those kept. */
  adds: string;
  /** The words in the draft that adding would replace, when the field hasn't started from them; else null. */
  replaces: string | null;
};
