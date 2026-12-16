import { clsx } from "clsx";
import type { PageToolbarProps } from "./type";

/** The bar over the page: its name, and what can be done on it as a whole. */
export function PageToolbar({ title, children }: PageToolbarProps) {
  return (
    <div
      className={clsx(
        // layout: what doesn't fit scrolls inside the bar instead of spilling over the Markdown beside it
        "flex h-10 shrink-0 items-center gap-3 overflow-x-auto",
        // spacing
        "px-4",
        // shape and color
        "border-b border-line bg-white",
      )}
    >
      <h2 className="min-w-12 truncate text-[13px] font-semibold">{title}</h2>
      {children}
    </div>
  );
}
