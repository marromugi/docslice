import { type RefObject, useEffect } from "react";
import { rangeOf } from "@/lib/documents/chosenWords";
import type { Place, View } from "@/lib/documents/readView";

const names = ["said", "strong", "writing"] as const;

/** Marks in the document drawn in root the words that something is said of, those of the comment pointed at, and those
 * of the one being written; and gives the mark of each footnote its words to show when it is pointed at. Done again as
 * the document is drawn: its charts come after the rest. */
export function useHighlights(root: RefObject<HTMLElement | null>, view: View | null | undefined, strong: Place | null, writing: Place | null): void {
  useEffect(() => {
    const element = root.current;
    if (element === null || view == null) return;
    const places = { said: view.comments.filter((c) => !c.sent), strong: strong === null ? [] : [strong], writing: writing === null ? [] : [writing] };
    const draw = () => {
      for (const mark of element.querySelectorAll("sup")) {
        const note = view.notes[Number(/^\[(\d+)\]$/.exec(mark.textContent)?.[1] ?? 0) - 1];
        if (note !== undefined) mark.setAttribute("title", note.text.replace(/<[^>]*>/g, "").trim());
      }
      if (!("highlights" in CSS)) return;
      for (const name of names) {
        const ranges = places[name].flatMap((place) => rangeOf(element, place) ?? []);
        CSS.highlights.set(name, new Highlight(...ranges));
      }
    };
    draw();
    const drawn = new MutationObserver(draw);
    drawn.observe(element, { childList: true, subtree: true });
    return () => {
      drawn.disconnect();
      if ("highlights" in CSS) for (const name of names) CSS.highlights.delete(name);
    };
  }, [root, view, strong, writing]);
}
