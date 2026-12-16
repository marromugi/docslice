import { useState } from "react";
import type { UseWrittenWords } from "./type";

/** The words being written on one thing in the draft. The field shows the words the draft holds for it, and follows them,
 * until it holds words of its own: any the person writes, the draft's own words typed back included, and words the draft no
 * longer holds, as they were taken out or what holds them now has none. Those leave the field only as the person changes
 * them or the draft takes them, and replaces says the words that adding them would put them in place of.
 * Words a send took from the draft are done with: the field that followed them is empty after it.
 * kept is the draft's words, undefined when it holds none; put resolves to whether the draft took the words, "" to take
 * them out; sends is how many times the draft was sent. */
export function useWrittenWords(kept: string | undefined, put: (words: string) => Promise<boolean>, sends: number): UseWrittenWords {
  const words = kept ?? "";
  // over is the draft's words the field showed when its own began: the person has seen them.
  const [own, setOwn] = useState<{ text: string; over: string } | null>(null);
  // Adjusted while rendering, not in an Effect, so the field is never shown without the words the draft let go of.
  const [seen, setSeen] = useState({ words, sends });
  if (seen.words !== words || seen.sends !== sends) {
    setSeen({ words, sends });
    if (own === null && words === "" && seen.words !== "" && seen.sends === sends) setOwn({ text: seen.words, over: seen.words });
  }
  const text = own?.text ?? words;
  const written = text.trim();
  const replaces = own !== null && words !== "" && words !== own.over && words !== written ? words : null;
  return {
    text,
    write: (text) => {
      setOwn({ text, over: own?.over ?? words });
    },
    canAdd: written !== words,
    add: () => {
      void put(written).then((taken) => {
        if (!taken) return;
        setOwn((now) => {
          // Words written while the draft was taking these stay, begun over the ones it took.
          if (now !== null && now !== own) return { text: now.text, over: written };
          // Emptied by the person, the field is not to show again the words it has the draft let go of.
          return written === "" ? { text: "", over: "" } : null;
        });
      });
    },
    adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
    replaces,
    addsOnLeaving: own !== null && written !== words && written !== own.over && replaces === null,
  };
}
