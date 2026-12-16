import type { Piece } from "@/lib/documents/reply";

/** Whether two comments are on the same lines of page.md, with the same text. */
export function samePiece(a: Piece, b: Piece): boolean {
  return a.from === b.from && a.to === b.to && a.text === b.text;
}
