export type SegmentedControlProps<T extends string> = {
  options: readonly { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
  /** What the choice is about, read out before the options. */
  "aria-label": string;
  className?: string;
};
