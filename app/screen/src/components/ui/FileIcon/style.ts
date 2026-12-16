import { tv } from "@/lib/ui/tv";

export const fileIcon = tv({
  base: [
    // size
    "size-5 shrink-0",
    // drawing
    "fill-none stroke-current stroke-[1.5] [stroke-linecap:round] [stroke-linejoin:round]",
  ],
  variants: {
    shape: {
      sheet: "text-green-700",
      slide: "text-orange-600",
      page: "text-muted",
      text: "text-blue-700",
      folder: "text-amber-600",
    },
  },
});
