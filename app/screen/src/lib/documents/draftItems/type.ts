import type { AreaPlace } from "@/lib/documents/areaOf";

/** What taking one item out is: the whole reply, or one note of a page's areas reply. */
export type DraftRemoval = { replyId: number; note?: number | "page" };

/** One thing a reply holds, as the person reads it. */
export type DraftItem = {
  key: string;
  /** Where it is: the page, and the doubt, flow or area it is on. */
  where: string;
  /** The kind its box says, or flow for words on a flow, for its color; null for the rest. */
  kind: string | null;
  text: string;
  /** How its box's text is to be laid out; left out when it is no box, or its box asks none. */
  layout?: string;
  /** Whether its box overlaps none of the areas its page has now; undefined when it is no box, or those areas aren't
   * known. */
  overNoArea?: boolean;
  remove: DraftRemoval;
};

/** The page on screen, its size in the units of each area's box, and its areas, each with the box a note on it is put as,
 * to name the area a note is on. */
export type Shown = { page: number; size: [width: number, height: number]; areas: AreaPlace[] };
