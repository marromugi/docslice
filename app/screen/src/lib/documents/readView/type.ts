/** A place on a page's picture, in parts of its width and height. */
export type Spot = { page: number; x: number; y: number; w: number; h: number };

/** The piece of a document a comment is about: the words chosen, a whole block when quote is empty, or the whole page
 * when from is 0. */
export type Place = {
  /** Lines of the document, from 1. */
  from: number;
  to: number;
  /** What the block is, for a person: chart, table. */
  what: string;
  quote: string;
  /** Which of the places that hold those words, from 0. */
  nth: number;
};

/** What a person says, and what was done about it. */
export type Comment = Place & {
  id: number;
  said: string;
  /** Where in the file its lines come from. */
  marks: string[];
  sent: boolean;
  /** The comment sent before that this replies to; 0 for none. */
  reply: number;
  /** The question of the agent's own this answers; 0 for none. */
  ask: number;
  /** What was done about it; empty until something is. */
  result: "" | "done" | "kept" | "asked";
  answer: string;
  /** The last comment sent when it was answered; 0 when that was not recorded. */
  after: number;
};

/** What the agent asks the person of a piece of the document. */
export type Question = { id: number; from: number; to: number; marks: string[]; text: string; options: string[] };

/** A page's document, and what was said of it. */
export type View = {
  /** Whether the page has a document. A page without one has comments and questions of the whole of it, and nothing
   * else. */
  written: boolean;
  /** Tells this document from one written since; empty without one. */
  mark: string;
  /** The document with its footnotes taken out, each line staying where it is. */
  body: string;
  notes: { line: number; text: string }[];
  /** For each line, where it comes from. */
  spots: Spot[][];
  /** Where each mark lies. */
  places: ReadonlyMap<string, Spot>;
  comments: Comment[];
  questions: Question[];
};
