import { useWrittenWords } from "@/hooks/documents/useWrittenWords";
import type { Shown } from "@/lib/documents/draftItems";
import { takesNote } from "@/lib/documents/takesNote";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, kept in the form as useWrittenWords keeps words. A note can be put on a
 * flow that was read, and on any other area that has a place on the page.
 * notes are the draft's notes on the page's areas, by the area's number; onNote resolves to whether the draft took it. */
export function useNoteForm(
  selected: Shown["areas"][number] | null,
  notes: ReadonlyMap<number, string>,
  onNote: (on: Shown["areas"][number], said: string) => Promise<boolean>,
): UseNoteForm {
  const takes = selected !== null && takesNote(selected);
  const words = useWrittenWords(selected === null ? undefined : notes.get(selected.area.n), (said) => {
    if (selected === null || !takes) throw new Error("a note was put on an area with no place on the page");
    return onNote(selected, said);
  });
  return { ...words, canAdd: takes && words.canAdd };
}
