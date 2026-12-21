import type { Document } from "@/lib/documents/parseDocument";
import type { Progress } from "@/lib/documents/readProgress";

/** One page of a document as the page list tells it. */
export type PageSummary = {
  /** The page's number, from 1. */
  n: number;
  /** The sheet's name; empty for a page of anything else. */
  name: string;
  /** The first heading of what was written of it; empty for none. */
  title: string;
  /** The workbook does not show the sheet. */
  hidden: boolean;
  /** Claude left it out of the document: nothing on it to write. */
  left: boolean;
  /** The page's width over its height. */
  ratio: number;
  written: boolean;
  /** Comments not sent, and questions with no answer sent. */
  drafts: number;
  questions: number;
};

/** A document, where it stands, and its pages in page order. */
export type DocumentPages = { document: Document; progress: Progress; pages: PageSummary[] };
