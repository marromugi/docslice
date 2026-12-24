export type WrittenMarkdownProps = {
  markdown: string;
  /** Draws what the blocks hold and not the blocks, for a footnote. */
  inside?: boolean;
  /** Draws the blocks with their lines alone, to read and not to comment on. */
  plain?: boolean;
};
