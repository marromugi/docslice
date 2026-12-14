import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";

export type NoteFormProps = {
  /** The page shown. */
  page: number;
  /** The selected area; null when none is. */
  selected: Shown["areas"][number] | null;
  /** The notes on the page's areas, in the draft or last sent, by the area's number. */
  notes: ReadonlyMap<number, string>;
  /** The draft can't be changed now. */
  disabled: boolean;
  onNote: (box: DrawnBox) => Promise<boolean>;
};
