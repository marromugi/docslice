import { tv } from "@/lib/ui/tv";

export const textInput = tv({
  base: [
    // shape
    "rounded-md border border-control-line px-2 py-1",
    // typography
    "font-sans text-[13px]/5",
    // color
    "bg-white text-ink placeholder:text-faint focus:border-accent focus:outline-none disabled:bg-ground",
  ],
});
