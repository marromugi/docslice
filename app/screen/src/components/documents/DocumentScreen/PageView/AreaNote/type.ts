import type { Shown } from "@/lib/documents/draftItems";

export type AreaNoteProps = {
  /** The selected area, with the box a note on it is put as. */
  selected: Shown["areas"][number];
  /** The note that stands on each of the page's areas, by the area's number. */
  notes: ReadonlyMap<number, string>;
  /** The draft can't be changed now. */
  disabled: boolean;
  /** Puts the note in the draft; resolves to whether the draft took it. */
  onNote: (on: Shown["areas"][number], said: string) => Promise<boolean>;
  /** The person goes to the field. */
  onEnter: () => void;
  /** Lets the area go, so the bar takes words about the whole page again: Escape in the field. */
  onLeave: () => void;
};
