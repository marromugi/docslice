import { clsx } from "clsx";
import { Pill } from "@/components/ui/Pill";
import type { PageToolbarProps } from "./type";

/** The bar over the page: its name, how many areas and doubts it has, and what can be done on it as a whole. */
export function PageToolbar({ title, areas, doubts, children }: PageToolbarProps) {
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
      {areas === null ? null : <span className="shrink-0 text-xs whitespace-nowrap text-muted">{areas === 1 ? "1 area" : `${String(areas)} areas`}</span>}
      {doubts !== null && doubts > 0 ? <Pill tone="warning" className="shrink-0">{doubts === 1 ? "1 doubt" : `${String(doubts)} doubts`}</Pill> : null}
      {children}
    </div>
  );
}
