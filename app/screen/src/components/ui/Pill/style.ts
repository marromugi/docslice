import { tv } from "@/lib/ui/tv";

export const pill = tv({
  slots: {
    base: [
      // layout
      "inline-flex items-center gap-1.5",
      // shape
      "rounded-full px-2 py-0.5",
      // typography
      "text-xs/4 font-medium whitespace-nowrap",
    ],
    dot: "size-1.5 shrink-0 rounded-full",
  },
  variants: {
    tone: {
      neutral: { base: "bg-ground text-muted", dot: "bg-faint" },
      accent: { base: "bg-selected text-accent", dot: "bg-accent" },
      success: { base: "bg-success-ground text-success", dot: "bg-success-dot" },
      warning: { base: "bg-warning-ground text-warning", dot: "bg-warning-dot" },
      danger: { base: "bg-danger-ground text-error", dot: "bg-error" },
    },
  },
  defaultVariants: { tone: "neutral" },
});
