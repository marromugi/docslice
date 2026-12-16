export type ThreadsProps = {
  /** Lines of the document, from 1; 0 to 0 for what is said of the whole page. */
  from: number;
  to: number;
  /** The line is a footnote's. */
  footnote?: boolean;
};
