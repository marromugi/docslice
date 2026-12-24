import type { ReadFailure } from "@/lib/documents/getJson";
import type { Comment, Place, Question, Spot, View } from "@/lib/documents/readView";

/** The comment being written. */
export type Writing = {
  /** Where it goes. Of a document rewritten since it was begun, the whole page, with the words it was about kept. */
  place: Place;
  /** The mark of the document it was begun beside. */
  beside: string;
  said: string;
  /** The comment it changes; null for a new one. */
  was: Comment | null;
  /** The comment it replies to, or the agent's own question it answers; 0 for none. */
  reply: number;
  ask: number;
};

/** What is lit on the page's picture. bring: scroll to it, or, with "pane", within its own pane alone. */
export type Light = { spots: Spot[]; bring: boolean | "pane" };

export type Review = {
  /** What was written of the page and said of it; undefined until it is read. */
  view: View | undefined;
  failure: ReadFailure | null;
  /** Shows view as the page, until it is read again. */
  change: (view: View) => void;
  writing: Writing | null;
  saving: boolean;
  /** What stands in the way of what was just tried, in words for people; null for nothing. */
  problem: string | null;
  light: Light;
  /** The place whose words are marked more strongly, while it is pointed at. */
  strong: Place | null;
  /** Begins a comment on a place, a reply to a comment sent, or an answer to a question. A comment half written comes first. */
  write: (place: Place) => void;
  answer: (to: { reply: Comment } | { ask: Question }) => void;
  /** Keeps said as the answer to the question, as it is. */
  choose: (ask: Question, said: string) => void;
  edit: (comment: Comment) => void;
  remove: (comment: Comment) => void;
  type: (said: string) => void;
  save: () => void;
  cancel: () => void;
  /** Reports whether a comment is half written, and then says to finish it. */
  unfinished: () => boolean;
  /** Lights where lines of the document come from. */
  pointLines: (from: number, to: number, bring?: boolean) => void;
  /** Lights where a comment is about, and marks its words. */
  pointComment: (comment: Place & { marks: string[]; sent: boolean }, bring?: boolean) => void;
  leave: () => void;
};
