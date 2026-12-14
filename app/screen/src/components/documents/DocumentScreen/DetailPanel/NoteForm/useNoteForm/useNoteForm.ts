import { useState } from "react";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, starting from the one the draft holds for it. When the draft comes to hold
 * another, as another box is the one on the area once the first is taken out, the form starts again from that one if nothing
 * was written since; else what is written stays, and replaces says the words that adding it would put it in place of. A
 * note taken out leaves what is written. notes are the draft's notes on the page's areas, by the area's number. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => void): UseNoteForm {
  const kept = selected === null ? undefined : notes.get(selected.area.n);
  const [text, setText] = useState(kept ?? "");
  // Adjusted while rendering, not in an Effect, so the form never shows the old words over the new ones.
  const [shownKept, setShownKept] = useState(kept);
  const written = text.trim();
  const unchanged = written === (shownKept ?? "");
  if (shownKept !== kept && (unchanged || kept === written)) {
    setShownKept(kept);
    if (unchanged && kept !== undefined) setText(kept);
  }
  const box = selected?.box ?? null;
  return {
    text,
    write: setText,
    canAdd: box !== null && written !== "" && written !== kept,
    add: () => {
      if (box !== null) onNote({ ...box, said: written });
    },
    adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
    replaces: kept !== undefined && kept !== "" && shownKept !== kept ? kept : null,
  };
}
