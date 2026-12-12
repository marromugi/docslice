import { tv } from "@/lib/ui/tv";

export const button = tv({
  base: [
    // shape
    "rounded-[3px] border px-[7px] py-0.5",
  ],
  variants: {
    tone: {
      plain: [
        // color
        "border-[#767676] bg-[#efefef] text-black hover:bg-[#e5e5e5] active:bg-[#f5f5f5]",
        // typography
        "font-[Arial] text-[13.3333px] leading-[normal]",
      ],
      accent: [
        // shape
        "rounded-md px-3 py-1",
        // color
        "border-accent bg-accent text-white hover:bg-accent/90 disabled:border-line disabled:bg-ground disabled:text-faint",
        // typography
        "text-[13px] font-medium",
      ],
    },
  },
  defaultVariants: { tone: "plain" },
});
