/** Where a box sits on a page's picture, in fractions of its width and height: left, top, width, height. */
export type At = [left: number, top: number, width: number, height: number];

/** An area as it was when a box was linked to it: areas cut again are numbered anew, so the number alone doesn't name
 * one. The app's own: it stays out of what the CLI reads. */
export type ToArea = {
  kind: string;
  /** Its place in page units: left, top, width, height. */
  box: [left: number, top: number, width: number, height: number];
};

/** A box over a page's areas, with what a person wrote of it. */
export type DrawnBox = {
  kind: string;
  at: At;
  said: string;
  /** How the text in the box is to be laid out, in a person's words, for the `reshape` of the area the box becomes; left
   * out when nothing is asked. */
  reshape?: string;
  /** What the box is to another box (its letter) or area (its number); both or neither. */
  as?: "on" | "refer";
  to?: string | number;
  /** The area `to` was the number of; not in a link made before the app kept it. */
  toArea?: ToArea;
};

/** One reply as `docslice answer --from` reads it (PR #80), told apart by `on`. */
export type Reply =
  | { on: "answer"; page: number; id: string; answer: string; area?: number; kind?: string }
  | { on: "said"; page: number; id: string; said: string }
  | { on: "flow"; page: number; flow: number; said: string }
  | {
      on: "areas";
      page: number;
      boxes: DrawnBox[];
      said: string;
      ordered: boolean;
      /** `said` is the screen's own words for taking back all that was sent, not a person's; only with no box. The app's
       * own, as toArea is. */
      takenBack?: true;
    };

/** The reply over a page's areas: every box on the page, and what is said of the page as a whole. */
export type AreasReply = Extract<Reply, { on: "areas" }>;
