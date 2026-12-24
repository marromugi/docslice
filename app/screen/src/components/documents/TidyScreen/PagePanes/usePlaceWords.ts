import { type RefObject, useEffect, useRef } from "react";
import { blockSelector, linesOf, rangeOf } from "@/lib/documents/chosenWords";
import { bringInPane } from "@/lib/ui/bringInPane";

export type Lines = { from: number; to: number; words: string };

/** The words as they are drawn: without the marks Markdown and HTML put around them. */
function plain(words: string): string {
  return words
    .replace(/<[^>]*>/g, "")
    .replace(/\[\^[^\]\s]+\]:?/g, "")
    .replace(/^\s*(?:#+|[-*]|\d+\.)\s+/gm, "")
    .replace(/[|*`]/g, "");
}

/** Marks in the document drawn in root the words at lines, or the whole blocks that hold them when the words are not
 * drawn as they are written, anew whenever body, what is drawn, changes; and brings the first into sight once for each
 * lines given. */
export function usePlaceWords(root: RefObject<HTMLElement | null>, lines: Lines[], body: string): void {
  const brought = useRef<Lines[]>(null);
  useEffect(() => {
    const element = root.current;
    if (element === null) return;
    const ranges = lines.flatMap(({ from, to, words }) => {
      const drawn = rangeOf(element, { from, to, what: "", quote: plain(words), nth: 0 });
      if (drawn !== null) return [drawn];
      return [...element.querySelectorAll<HTMLElement>(blockSelector)].flatMap((block) => {
        const at = linesOf(block);
        if (at.to < from || at.from > to) return [];
        const whole = document.createRange();
        whole.selectNodeContents(block);
        return [whole];
      });
    });
    const first = ranges[0]?.startContainer;
    if (brought.current !== lines) bringInPane(first instanceof Element ? first : first?.parentElement, { block: "center" });
    brought.current = lines;
    if (!("highlights" in CSS)) return;
    CSS.highlights.set("said", new Highlight(...ranges));
    return () => {
      CSS.highlights.delete("said");
    };
  }, [root, lines, body]);
}
