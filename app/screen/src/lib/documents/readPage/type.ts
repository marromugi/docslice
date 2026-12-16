/** A text of the file that page.md holds fewer times (now) than the one build wrote (built). */
export type MissingText = { text: string; now: number; built: number };

/** What the last check of page.md against the file's texts found. */
export type TextCheck = {
  missing: MissingText[];
  /** page.md is still the one that was checked. */
  current: boolean;
};

/** A page's page.md. */
export type PageMarkdown = {
  /** page.md, null when there is none. */
  markdown: string | null;
  /** Tells this page.md from another, for an edit of it to name; null when there is none. */
  markdownMark: string | null;
  /** page.md is not the one build last wrote: it was changed by hand. */
  handEdited: boolean;
  /** null when it was never checked. */
  textCheck: TextCheck | null;
};

/** One page as WORK holds it. */
export type Page = PageMarkdown &
  (
    | { state: "unbuilt"; n: number }
    | { state: "chartOnly"; n: number }
    | {
        state: "built";
        n: number;
        /** The page's picture can be had from pictureUrl. */
        picture: boolean;
      }
  );
