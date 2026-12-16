import type { At } from "@/lib/documents/reply";

/** One box drawn on a page. */
export type PageBox = {
  /** Its place among the page's boxes, from 0. */
  index: number;
  /** The letter the CLI names it by. */
  letter: string;
  at: At;
  /** The person's comment on it; "" when there is none. */
  said: string;
};
