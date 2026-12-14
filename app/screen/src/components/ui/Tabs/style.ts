import { tv } from "@/lib/ui/tv";

export const tabs = tv({
  slots: {
    base: "flex min-h-0 flex-col",
    list: [
      // layout: tabs that don't fit scroll inside the row instead of spilling over what is beside it
      "flex shrink-0 gap-4 overflow-x-auto",
      // spacing
      "px-4",
      // shape: the line is drawn inside, so the selected tab covers it without leaving the scrolling row
      "shadow-[inset_0_-1px_0_var(--color-line)]",
    ],
    tab: [
      // layout
      "inline-flex shrink-0 items-center gap-1.5",
      // spacing
      "py-2",
      // shape
      "border-b-2",
      // typography
      "text-[13px]/5 font-medium whitespace-nowrap",
    ],
    count: "rounded-full bg-ground px-1.5 text-[11px]/4 text-muted",
    panel: "min-h-0 flex-1 overflow-auto",
  },
  variants: {
    selected: {
      true: { tab: "border-accent text-ink" },
      false: { tab: "border-transparent text-muted hover:text-ink" },
    },
  },
});
