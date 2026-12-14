import { useWrittenWords } from "@/hooks/documents/useWrittenWords";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, kept in the form as useWrittenWords keeps words.
 * notes are the draft's notes on the page's areas, by the area's number; onNote resolves to whether the draft took it. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => Promise<boolean>): UseNoteForm {
  const box = selected?.box ?? null;
  const words = useWrittenWords(selected === null ? undefined : notes.get(selected.area.n), (said) => {
    if (box === null) throw new Error("a note was put on an area with no place on the page");
    return onNote({ ...box, said });
  });
  return { ...words, canAdd: box !== null && words.canAdd };
}
