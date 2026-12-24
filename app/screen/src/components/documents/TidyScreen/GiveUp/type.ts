export type GiveUpProps = {
  /** Whether changes are being made, not the clean copy written. */
  redoing: boolean;
  onGiveUp: () => void;
};
