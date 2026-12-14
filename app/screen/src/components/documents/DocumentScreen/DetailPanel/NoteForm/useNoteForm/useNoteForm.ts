import { useState } from "react";
import type { Shown } from "@/lib/documents/draftItems";
import type { DrawnBox } from "@/lib/documents/reply";
import type { UseNoteForm } from "./type";

/** The note being written on the selected area. It shows the words the draft holds for the area, and follows them, until
 * the form holds words of its own: any the person writes, the draft's own words typed back included, and words the draft no
 * longer holds, as the note was taken out or a box without words is the one on the area. Those leave the form only as the
 * person changes them or the draft takes them, and replaces says the words that adding them would put them in place of.
 * The draft stands here for what was last sent where it says nothing of the page.
 * notes are those notes on the page's areas, by the area's number; onNote resolves to whether the draft took it. */
export function useNoteForm(selected: Shown["areas"][number] | null, notes: ReadonlyMap<number, string>, onNote: (box: DrawnBox) => Promise<boolean>): UseNoteForm {
  const kept = selected === null ? undefined : notes.get(selected.area.n);
  const words = kept ?? "";
  // over is the draft's words the form showed when its own began: the person has seen them.
  const [own, setOwn] = useState<{ text: string; over: string } | null>(null);
  // Adjusted while rendering, not in an Effect, so the form is never shown without the words the draft let go of.
  const [seen, setSeen] = useState(words);
  if (seen !== words) {
    setSeen(words);
    if (own === null && words === "") setOwn({ text: seen, over: seen });
  }
  const text = own?.text ?? words;
  const written = text.trim();
  const box = selected?.box ?? null;
  return {
    text,
    write: (text) => {
      setOwn({ text, over: own?.over ?? words });
    },
    canAdd: box !== null && written !== "" && written !== words,
    add: () => {
      if (box === null) return;
      void onNote({ ...box, said: written }).then((taken) => {
        if (taken) setOwn(null);
      });
    },
    adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
    replaces: own !== null && words !== "" && words !== own.over && words !== written ? words : null,
  };
}
