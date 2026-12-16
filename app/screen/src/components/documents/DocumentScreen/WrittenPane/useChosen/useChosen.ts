import { type RefObject, useEffect, useState } from "react";
import { chosenIn } from "@/lib/documents/chosenWords";
import type { Place } from "@/lib/documents/readView";

export type Chosen = { place: Place; x: number; y: number };

/** The words chosen in the document drawn in root, whose text is body, and the point of the window just under them;
 * null while none are, and while the document is scrolled from under the point. */
export function useChosen(root: RefObject<HTMLElement | null>, body: string | undefined): Chosen | null {
  const [chosen, setChosen] = useState<Chosen | null>(null);
  useEffect(() => {
    const element = root.current;
    if (element === null || body === undefined) return;
    const gone = new AbortController();
    const { signal } = gone;
    const look = () => {
      const now = chosenIn(element, body);
      if (now === null) {
        setChosen(null);
        return;
      }
      const box = now.range.getBoundingClientRect();
      setChosen({ place: now.place, x: box.right, y: box.bottom });
    };
    document.addEventListener("selectionchange", look, { signal });
    element.addEventListener(
      "scroll",
      () => {
        setChosen(null);
      },
      { signal, passive: true },
    );
    return () => {
      gone.abort();
      setChosen(null);
    };
  }, [root, body]);
  return chosen;
}
