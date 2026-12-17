export type PaneStatusProps = {
  id: number;
  /** Told once the document is queued again, so what says to hand it on by hand can go. */
  onSentAgain: () => void;
};
