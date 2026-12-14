import type { Link } from "@/lib/documents/linkLines";
import type { ShownLink } from "./type";

/** Each link as the layer draws it: selected when its box is, read as "Link from Box B to Area 1: a note on it", with
 * its arrowhead's marker named from id, and handlers that select its box or take it off. */
export function shownLinks(links: readonly Link[], selected: number | null, id: string, onSelect: (index: number) => void, onUnlink: (index: number) => void): ShownLink[] {
  return links.map((link) => ({
    ...link,
    selected: selected === link.index,
    label: `Link from Box ${link.letter} to ${link.to}: ${link.as === "on" ? "a note on it" : "referred to from it"}`,
    marker: `${id}-${String(link.index)}`,
    onClick: () => {
      onSelect(link.index);
    },
    onKeyDown: (event) => {
      if (event.key === "Enter" || event.key === " ") onSelect(link.index);
      else if (event.key === "Delete" || event.key === "Backspace") onUnlink(link.index);
      else return;
      event.preventDefault();
      event.stopPropagation();
    },
  }));
}
