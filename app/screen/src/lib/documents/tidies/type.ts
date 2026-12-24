import type { Document } from "@/lib/documents/parseDocument";

/** looking: proposals are being made; proposed: they wait for the person; making: what they took is being made. */
export type TidyState = "looking" | "proposed" | "making" | "finished" | "dropped";

/** Where in a document something is: words as its page's document has them, or the whole page with none. */
export type TidyPlace = { document: number; page: number; words: string[] };

export type TidyOption = { name: string; note: string; example: string };

export type TidyAnswer = {
  n: number;
  answer: "make" | "skip" | "change";
  /** The option taken, from 1; 0 for none. */
  option: number;
  /** The places to leave as they are, from 1. */
  except: number[];
  said: string;
};

/** One change of form, wherever it is to be made. */
export type Proposal = {
  n: number;
  what: string;
  why: string;
  /** What else comes with it, such as words there are fewer of. */
  note: string;
  /** A few lines as they would be, in Markdown. */
  example: string;
  options: TidyOption[];
  places: TidyPlace[];
  /** The person added it. */
  own: boolean;
  answer: TidyAnswer | null;
  /** Empty until something became of it. */
  result: "" | "made" | "undone";
  said: string;
};

/** A change the person asks for that nothing proposed. */
export type Own = { said: string; places: TidyPlace[] };

export type Tidy = {
  id: number;
  /** Empty when it was started for one document. */
  folder: string;
  wish: string;
  state: TidyState;
  startedAt: Date;
  documents: Document[];
  proposals: Proposal[];
  noticed: (TidyPlace & { said: string })[];
};
