import { useState } from "react";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, starting from the one kept for it; notes are the notes on the
 * page's areas, in the draft or last sent, by the area's number. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => void): UseNoteForm {
  const kept = selected === null ? undefined : notes.get(selected.area.n);
  const [text, setText] = useState(kept ?? "");
  const box = selected?.box ?? null;
  return {
    text,
    write: setText,
    canAdd: box !== null && text.trim() !== "" && text.trim() !== kept,
    add: () => {
      if (box !== null) onNote({ ...box, said: text.trim() });
    },
    adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
  };
}
