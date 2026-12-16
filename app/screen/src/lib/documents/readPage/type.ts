/** A place on the page, in page units: x, y, width, height. */
export type Box = [x: number, y: number, width: number, height: number];

/** Lines of page.md, from 1, both included. */
export type Lines = [first: number, last: number];

/** One area build drew on the page. */
export type Area = {
  n: number;
  kind: string;
  label: string;
  /** null for an area with no place on the page. */
  box: Box | null;
  /** The lines of page.md written from the area; null when none were, or the page was built before build kept them. */
  pageMdLines: Lines | null;
  /** build read boxes and lines from it. */
  flow: boolean;
  /** Nothing of it is written in page.md: areas.json or an answer leaves it out. */
  omitted: boolean;
};

/** One answer offered to a flow question. */
export type DoubtOption = { says: string; value: string };

/** Something build was unsure of on the page, and the answers it takes. */
export type Doubt = {
  id: string;
  what: string;
  /** The areas the doubt is about. */
  areas: number[];
  /** The area a flow question is inside. */
  within: number | null;
  options: DoubtOption[] | null;
  /** How to write an answer of one's own to a flow question. */
  write: string | null;
  choices: string[];
  note: string | null;
};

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
    | { state: "chartOnly"; n: number; doubts: Doubt[] }
    | {
        state: "built";
        n: number;
        /** The page's picture can be had from pictureUrl. */
        picture: boolean;
        /** build kept each area's lines of page.md: the page was built after it began to. */
        linesKept: boolean;
        /** The page's width and height, in the units of each area's box. */
        size: [width: number, height: number];
        areas: Area[];
        doubts: Doubt[];
      }
  );
