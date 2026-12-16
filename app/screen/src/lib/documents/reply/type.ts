/** Where a box sits on a page's picture, in fractions of its width and height: left, top, width, height. */
export type At = [left: number, top: number, width: number, height: number];

/** A box drawn on a page, and the person's comment on it; "" when there is none. */
export type WordsBox = { at: At; said: string };

/** Some lines of page.md, from 1, both ends included, and what they held when they were chosen, joined by newlines. */
export type Piece = { from: number; to: number; text: string };

/** The person's comment on some lines of page.md. */
export type WordsLines = Piece & { said: string };

/** What a person wrote to improve of a page, as `docslice words --from` reads it. */
export type Reply = {
  page: number;
  /** What is written of the whole page; "" when nothing is. */
  said: string;
  lines: WordsLines[];
  /** The boxes drawn on the page, each lettered by its place here. */
  boxes: WordsBox[];
};
