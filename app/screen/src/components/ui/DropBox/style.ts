import { tv } from "@/lib/ui/tv";

export const dropBox = tv({
  base: [
    // shape
    "rounded-md border border-dashed",
    // spacing
    "mb-6 px-5 py-4",
  ],
  variants: {
    tone: {
      plain: "border-line",
      highlighted: "border-accent bg-[#ddf4ff]",
    },
  },
  defaultVariants: { tone: "plain" },
});
