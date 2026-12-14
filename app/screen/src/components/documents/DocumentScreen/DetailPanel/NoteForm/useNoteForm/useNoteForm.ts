import { useState } from "react";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, starting from the one the draft holds for it, and again from the one it
 * holds when that becomes another, so words are never replaced before they were shown. A note taken out leaves what is
 * written. notes are the draft's notes on the page's areas, by the area's number. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => void): UseNoteForm {
  const kept = selected === null ? undefined : notes.get(selected.area.n);
  const [text, setText] = useState(kept ?? "");
  // Adjusted while rendering, not in an Effect, so the form never shows the old words over the new ones.
  const [shownKept, setShownKept] = useState(kept);
  if (shownKept !== kept) {
    setShownKept(kept);
    if (kept !== undefined) setText(kept);
  }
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
