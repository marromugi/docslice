import { useState } from "react";
import type { UseWrittenWords } from "./type";

/** The words being written on one thing in the draft. The field shows the words the draft holds for it, and follows them,
 * until it holds words of its own: any the person writes, the draft's own words typed back included, and words the draft no
 * longer holds, as they were taken out or what holds them now has none. Those leave the field only as the person changes
 * them or the draft takes them, and replaces says the words that adding them would put them in place of.
 * The draft stands here for what was last sent where it says nothing of the page.
 * kept is the draft's words, undefined when it holds nothing there; put resolves to whether the draft took the words. */
export function useWrittenWords(kept: string | undefined, put: (words: string) => Promise<boolean>): UseWrittenWords {
  const words = kept ?? "";
  // over is the draft's words the field showed when its own began: the person has seen them.
  const [own, setOwn] = useState<{ text: string; over: string } | null>(null);
  // Adjusted while rendering, not in an Effect, so the field is never shown without the words the draft let go of.
  const [seen, setSeen] = useState(words);
  if (seen !== words) {
    setSeen(words);
    if (own === null && words === "") setOwn({ text: seen, over: seen });
  }
  const text = own?.text ?? words;
  const written = text.trim();
  return {
    text,
    write: (text) => {
      setOwn({ text, over: own?.over ?? words });
    },
    canAdd: written !== "" && written !== words,
    add: () => {
      void put(written).then((taken) => {
        // Words written while the draft was taking these stay, begun over the ones it took.
        if (taken) setOwn((now) => (now === null || now === own ? null : { text: now.text, over: written }));
      });
    },
    adds: kept === undefined ? "Add to the draft" : "Change it in the draft",
    replaces: own !== null && words !== "" && words !== own.over && words !== written ? words : null,
  };
}
