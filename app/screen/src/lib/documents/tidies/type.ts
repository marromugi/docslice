import type { Document } from "@/lib/documents/parseDocument";

/** writing: the clean copy is being written; review: it waits for the person; redoing: what they asked for is being made. */
export type TidyState = "writing" | "review" | "redoing" | "finished" | "dropped";

export type TidyModel = "haiku" | "sonnet";

/** Where in a document something is: words as its page's document has them, or the whole page with none. */
export type TidyPlace = { document: number; page: number; words: string[] };

/** keep: as the clean copy has it; back: as it was before; change: as said tells. */
export type TidyAnswer = { n: number; answer: "keep" | "back" | "change"; said: string };

/** A page the clean copy changed. */
export type TidyPage = {
  n: number;
  document: number;
  page: number;
  what: string;
  /** Where the writer was in doubt. */
  look: { words: string[]; said: string }[];
  /** What the page lost or gained since before, a line each. */
  compared: string[];
  answer: TidyAnswer | null;
  /** What became of the change asked for; empty until something did. */
  result: "" | "made" | "undone";
  said: string;
};

export type Tidy = {
  id: number;
  /** Empty when it was started for one document. */
  folder: string;
  wish: string;
  model: TidyModel;
  state: TidyState;
  startedAt: Date;
  documents: Document[];
  pages: TidyPage[];
  noticed: (TidyPlace & { said: string })[];
};
