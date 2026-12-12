import { tv } from "@/lib/ui/tv";

export const segmentedControl = tv({
  slots: {
    base: [
      // layout
      "inline-flex",
      // shape
      "rounded-md border border-line p-0.5",
      // color
      "bg-ground",
    ],
    option: [
      // shape
      "rounded px-2.5 py-0.5",
      // typography
      "text-xs/5 font-medium",
    ],
  },
  variants: {
    pressed: {
      true: { option: "bg-white text-ink shadow-xs" },
      false: { option: "text-muted hover:text-ink" },
    },
  },
});
