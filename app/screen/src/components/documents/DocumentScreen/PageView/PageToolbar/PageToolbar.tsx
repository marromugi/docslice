import { clsx } from "clsx";
import { Pill } from "@/components/ui/Pill";
import type { PageToolbarProps } from "./type";

/** The bar over the page: its name, and how many areas and doubts it has. */
export function PageToolbar({ title, areas, doubts }: PageToolbarProps) {
  return (
    <div
      className={clsx(
        // layout
        "flex h-10 shrink-0 items-center gap-3",
        // spacing
        "px-4",
        // shape and color
        "border-b border-line bg-white",
      )}
    >
      <h2 className="truncate text-[13px] font-semibold">{title}</h2>
      {areas === null ? null : <span className="text-xs text-muted">{areas === 1 ? "1 area" : `${String(areas)} areas`}</span>}
      {doubts !== null && doubts > 0 ? <Pill tone="warning">{doubts === 1 ? "1 doubt" : `${String(doubts)} doubts`}</Pill> : null}
    </div>
  );
}
