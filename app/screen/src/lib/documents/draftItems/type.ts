/** One reply of the draft, as the person reads it. */
export type DraftItem = {
  /** The reply's id, to take it out by. */
  id: number;
  /** Where it is: the page, and the boxes drawn. */
  where: string;
  /** The page's words, then each comment after the lines or the box it is on. */
  text: string;
};
