import type { Area } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";

/** What taking one item out of the draft is: the whole reply, or one note of a page's areas reply. */
export type DraftRemoval = { replyId: number; note?: number | "page" };

/** One thing the draft will send, as the person reads it. */
export type DraftItem = {
  key: string;
  /** Where it is: the page, and the doubt, flow or area it is on. */
  where: string;
  /** The kind of area it is on, for its color; null when it isn't on an area. */
  kind: string | null;
  text: string;
  remove: DraftRemoval;
};

/** The page on screen and its areas, each with the box a note on it is put as, to name the area a note is on. */
export type Shown = { page: number; areas: { area: Area; box: DrawnBox | null }[] };
