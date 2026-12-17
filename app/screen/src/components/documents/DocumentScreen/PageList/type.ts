import type { LinkProps } from "@/hooks/common/useRoute";

/** One page as the list shows it. */
export type PageItem = {
  n: number;
  title: string;
  /** The URL of its picture. */
  picture: string;
  current: boolean;
  link: LinkProps;
  /** What is special about it or waits in it, such as "Hidden in the file · 2 comments"; null for nothing. */
  note: string | null;
  /** Questions with no answer sent. */
  questions: number;
  /** Hidden in the file, and so left out of the document. */
  left: boolean;
};

export type PageListProps = { pages: PageItem[] };
