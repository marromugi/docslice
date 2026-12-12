import { tv } from "@/lib/ui/tv";

export const tabs = tv({
  slots: {
    base: "flex min-h-0 flex-col",
    list: [
      // layout
      "flex shrink-0 gap-4",
      // spacing
      "px-4",
      // shape
      "border-b border-line",
    ],
    tab: [
      // layout
      "-mb-px inline-flex items-center gap-1.5",
      // spacing
      "py-2",
      // shape
      "border-b-2",
      // typography
      "text-[13px]/5 font-medium",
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
