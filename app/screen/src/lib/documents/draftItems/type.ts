import type { AreaPlace } from "@/lib/documents/areaOf";

/** What taking one item out of the draft is: the whole reply, or one note of a page's areas reply. */
export type DraftRemoval = { replyId: number; note?: number | "page" };

/** One thing the draft will send, as the person reads it. */
export type DraftItem = {
  key: string;
  /** Where it is: the page, and the doubt, flow or area it is on. */
  where: string;
  /** The kind its box says, or flow for words on a flow, for its color; null for the rest. */
  kind: string | null;
  text: string;
  remove: DraftRemoval;
};

/** The page on screen and its areas, each with the box a note on it is put as, to name the area a note is on. */
export type Shown = { page: number; areas: AreaPlace[] };
