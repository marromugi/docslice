export type UseNoteForm = {
  text: string;
  write: (text: string) => void;
  /** Whether the note can go in the draft: the area has a place on the page, something is written, and it isn't what
   * the draft holds already. */
  canAdd: boolean;
  add: () => void;
  /** What adding says: adding a note, or changing the one the draft holds. */
  adds: string;
  /** The words in the draft that adding would replace, when the form hasn't started from them; else null. */
  replaces: string | null;
};
