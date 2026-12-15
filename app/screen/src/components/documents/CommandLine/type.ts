export type CommandLineProps = {
  /** The line to show and copy. */
  command: string;
  /** Show only the button, and the line only once copying fails. */
  hideCommand?: boolean;
};
