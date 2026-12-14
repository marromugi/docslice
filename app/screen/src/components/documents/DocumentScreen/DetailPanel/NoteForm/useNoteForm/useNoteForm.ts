import { useState } from "react";
import type { UseNoteForm } from "./type";

/** The note being written, starting from kept, the one the draft holds. */
export function useNoteForm(kept: string, onNote: (said: string) => void): UseNoteForm {
  const [text, setText] = useState(kept);
  const said = text.trim();
  return {
    text,
    write: setText,
    canAdd: said !== "" && said !== kept,
    add: () => {
      onNote(said);
    },
  };
}
