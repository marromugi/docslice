export type StartTidyProps = {
  /** The folder's name, or the document's WORK folder. */
  target: string;
  /** What the app is asked to tidy. */
  of: { folder: string } | { document: number };
  /** What is tidied, for a person: the folder's name or the document's. */
  name: string;
  /** What the button says. */
  label: string;
  /** Why it can't be started; null when it can. */
  why: string | null;
  /** The documents whose proposals not answered yet it drops. */
  drops?: string[];
};
