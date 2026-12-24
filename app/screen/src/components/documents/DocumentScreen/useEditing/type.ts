/** The page's document while a person edits it by hand. */
export type Editing = {
  /** The text as it is being written; null when it is not edited. */
  text: string | null;
  /** The text is being read or saved. */
  busy: boolean;
  /** What stands in the way, or what to know of the last save, in words for people; null for nothing. */
  problem: string | null;
  notice: string | null;
  begin: () => void;
  type: (text: string) => void;
  save: () => void;
  cancel: () => void;
  /** Reports whether there are changes not saved, and then says to save them. */
  unfinished: () => boolean;
};
