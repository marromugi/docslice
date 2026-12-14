import { useState } from "react";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area, starting from the one the draft holds for it. When the draft comes to hold
 * another, as another box is the one on the area once the first is taken out, the form starts again from that one if its
 * words are still those it started from; else what is written stays, and replaces says the words that adding it would put
 * it in place of. A box without words, or none, leaves what is written. notes are the draft's notes on the page's areas, by
 * the area's number. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => void): UseNoteForm {
  const kept = selected === null ? undefined : notes.get(selected.area.n);
  const [text, setText] = useState(kept ?? "");
  const written = text.trim();
  // What the draft held at the last look, and the words of it the form has shown. Looked at again only when the draft
  // changes, so nothing typed is taken for untouched. Adjusted while rendering, not in an Effect, so the form never shows
  // the old words over the new ones.
  const [draft, setDraft] = useState({ kept, shown: kept });
  if (draft.kept !== kept) {
    const untouched = written === (draft.shown ?? "");
    setDraft({ kept, shown: untouched || kept === undefined || kept === written ? kept : draft.shown });
    if (untouched && kept !== undefined && kept !== "") setText(kept);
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
    replaces: kept !== undefined && kept !== "" && kept !== draft.shown && kept !== written ? kept : null,
  };
}
