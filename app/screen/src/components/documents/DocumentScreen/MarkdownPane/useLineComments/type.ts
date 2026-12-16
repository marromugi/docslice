import type { UseWrittenWords } from "@/hooks/documents/useWrittenWords";
import type { Piece, WordsLines } from "@/lib/documents/reply";

export type LineCommentsOptions = {
  /** The page's number. */
  n: number;
  /** page.md; null when there is none to show. */
  markdown: string | null;
  /** The draft can be changed now. */
  ready: boolean;
  /** The comments the draft holds on lines of this page.md. */
  drafted: WordsLines[];
  /** Puts what is written on a piece in the draft, nothing written taking it out; resolves to whether the app took it. */
  onSay: (piece: Piece, said: string) => Promise<boolean>;
};

/** One line of page.md: its number from 1, its text, and whether it is commented on and chosen. */
export type SourceLine = { n: number; text: string; commented: boolean; chosen: boolean };

/** The lines chosen, and what is being written on them. */
export type ChosenLines = {
  piece: Piece;
  /** page.md still holds the lines as they were chosen. */
  current: boolean;
  words: Omit<UseWrittenWords, "addsOnLeaving">;
  /** Why nothing can be written on them; null when it can. */
  problem: string | null;
  /** They were chosen with the pointer: the person goes on to write. */
  begun: boolean;
  /** Puts what is written in the draft when it isn't there yet, as the person leaves the field. */
  keep: () => void;
  /** Lets go of the lines and of what was written on them, out of the draft too. */
  takeOut: () => void;
  /** Lets go of the lines. */
  close: () => void;
  /** The draft holds a comment on them. */
  drafted: boolean;
};

export type UseLineComments = {
  lines: SourceLine[];
  /** The pieces commented on that page.md no longer holds as they were. */
  changed: Piece[];
  /** null when no lines are chosen, and while the pointer is choosing them. */
  chosen: ChosenLines | null;
  /** Chooses line n, or the lines commented on it is among. */
  choose: (n: number, pointer: boolean) => void;
  /** Chooses the lines from the one chosen first to n. */
  extend: (n: number, pointer: boolean) => void;
  /** Chooses a piece commented on. */
  open: (piece: Piece) => void;
  /** The pointer is pressed on line n's number, and moves onto line n. */
  press: (n: number) => void;
  moveOnto: (n: number) => void;
};
