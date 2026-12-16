/** Where a box sits on a page's picture, in fractions of its width and height: left, top, width, height. */
export type At = [left: number, top: number, width: number, height: number];

/** A box drawn on a page, and the person's comment on it; "" when there is none. */
export type WordsBox = { at: At; said: string };

/** One reply as `docslice answer --from` reads it, told apart by `on`. */
export type Reply =
  | { on: "answer"; page: number; id: string; answer: string; area?: number; kind?: string }
  | {
      on: "said";
      page: number;
      id: string;
      said: string;
      /** The doubt as the person read it; undefined in a draft kept before replies held it. */
      what?: string;
    }
  | {
      on: "words";
      page: number;
      /** What a person wrote to improve of the whole page; "" when nothing is. */
      said: string;
      /** The boxes drawn on the page, each lettered by its place here. */
      boxes: WordsBox[];
    };

/** What a person wrote to improve of a page, and of the boxes drawn on it. */
export type WordsReply = Extract<Reply, { on: "words" }>;
