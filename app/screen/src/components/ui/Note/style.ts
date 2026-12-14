import { tv } from "@/lib/ui/tv";

export const note = tv({
  variants: {
    tone: {
      muted: "text-muted",
      error: "text-error",
    },
  },
  defaultVariants: { tone: "muted" },
});
