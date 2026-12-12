import { tv } from "@/lib/ui/tv";

export const textArea = tv({
  base: [
    // shape
    "w-full resize-none rounded-md border border-control-line px-2 py-1.5",
    // typography
    "font-sans text-[13px]/5",
    // color
    "bg-white text-ink placeholder:text-faint focus:border-accent focus:outline-none disabled:bg-ground",
  ],
});
