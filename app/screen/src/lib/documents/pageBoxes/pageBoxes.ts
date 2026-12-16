import { boxLetter } from "@/lib/documents/boxLetter";
import type { Reply } from "@/lib/documents/reply";
import type { PageBox } from "./type";

/** The boxes drawn on a page, each with its letter; none when the draft holds nothing for the page. */
export function pageBoxes(words: Reply | undefined): PageBox[] {
  return (words?.boxes ?? []).map((box, index) => ({ index, letter: boxLetter(index), ...box }));
}
