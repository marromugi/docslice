import type { IconName } from "@/components/ui/Icon";

export type MenuEntry = { icon: IconName; label: string; act: () => void };

export type MenuProps = {
  /** Where it opens, in the window's pixels. */
  x: number;
  y: number;
  /** Its entries, a line between one group and the next. */
  groups: MenuEntry[][];
  onClose: () => void;
};
