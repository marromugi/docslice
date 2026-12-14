import type { Link } from "@/lib/documents/linkLines";

/** A link as the layer draws it, with what its line says and does. */
export type ShownLink = Link & {
  /** Its box is the one selected. */
  selected: boolean;
  /** What it is, as the line's button reads. */
  label: string;
  /** The marker its arrowhead uses, unique on the page. */
  marker: string;
  onClick: () => void;
  /** Enter or Space selects its box, Delete or Backspace takes it off; neither goes on to the picture. */
  onKeyDown: (event: { key: string; preventDefault: () => void; stopPropagation: () => void }) => void;
};
