export type NoteFormProps = {
  /** What the note is on. */
  label: string;
  placeholder: string;
  /** The note the draft holds there; "" when it holds none. */
  kept: string;
  /** What the button says: to add a note, and to change the one the draft holds. */
  add: string;
  change: string;
  /** The draft can't be changed now. */
  disabled: boolean;
  onNote: (said: string) => void;
};
