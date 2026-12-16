/** One reply of the draft, as the person reads it. */
export type DraftItem = {
  /** The reply's id, to take it out by. */
  id: number;
  /** Where it is: the page, and the doubt it is on or the boxes drawn. */
  where: string;
  /** For a page, its words, then each box's comment after the box's letter. */
  text: string;
};
