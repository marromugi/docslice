export type Tab<K extends string> = {
  key: K;
  label: string;
  /** Shown after the label, such as how many the tab holds. */
  count?: number;
};

export type TabsProps<K extends string> = {
  /** What the tabs choose between, for screen readers. */
  label: string;
  tabs: readonly Tab<K>[];
  selected: K;
  onSelect: (key: K) => void;
  /** The id of the panel the tabs control. */
  panel: string;
  /** Gives the tab with key its id, for the panel's aria-labelledby. */
  tabId: (key: K) => string;
};
