export type UseNoteForm = {
  text: string;
  write: (text: string) => void;
  /** Whether the note can go in the draft: the area has a place on the page, something is written, and it isn't what
   * is kept already. */
  canAdd: boolean;
  add: () => void;
  /** What adding says: adding a note, or changing the one kept. */
  adds: string;
};
