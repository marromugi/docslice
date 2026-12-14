import type { Document } from "@/lib/documents/parseDocument";

/** One page of a document as the page list tells it. */
export type PageSummary = {
  /** The page's number, from 1. */
  n: number;
  /** The sheet's name; null for a slide, a chart-only sheet, and a page grid has said nothing of. */
  name: string | null;
  /** The workbook does not show the sheet. */
  hidden: boolean;
  /** The sheet is a chart and nothing else. */
  chartOnly: boolean;
  /** build has written the page's doubts.json. */
  built: boolean;
  /** The page's doubts.json is there but can't be read now, as while build writes it again. */
  unreadable: boolean;
  /** How many doubts the page has; null when not built or unreadable. */
  doubts: number | null;
};

/** A document and its pages, in page order. */
export type DocumentPages = { document: Document; pages: PageSummary[] };
