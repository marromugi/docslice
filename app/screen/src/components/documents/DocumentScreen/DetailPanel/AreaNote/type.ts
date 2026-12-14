import type { Shown } from "@/lib/documents/draftItems";

export type AreaNoteProps = {
  /** The page shown. */
  page: number;
  /** The selected area; null when none is. */
  selected: Shown["areas"][number] | null;
  /** The notes the draft holds on the page's areas, by the area's number. */
  notes: ReadonlyMap<number, string>;
  /** The draft can't be changed now. */
  disabled: boolean;
  onNote: (on: Shown["areas"][number], said: string) => void;
};
