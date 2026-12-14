export type UseNoteForm = {
  text: string;
  write: (text: string) => void;
  /** Whether the note can go in the draft: something is written, and it isn't what the draft holds already. */
  canAdd: boolean;
  add: () => void;
};
