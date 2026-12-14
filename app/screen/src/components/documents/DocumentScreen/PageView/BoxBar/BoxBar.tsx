import { clsx } from "clsx";
import type { BoxBarProps } from "./type";

/** The bar between the page's toolbar and its picture: the selected box's controls, if any, and what can be done on
 * the picture now. It keeps one height whatever it holds, so selecting a box never moves the picture under the
 * pointer. */
export function BoxBar({ hint, children }: BoxBarProps) {
  return (
    <div
      className={clsx(
        // layout: one line; what doesn't fit scrolls inside the bar
        "flex h-11 shrink-0 items-center gap-2 overflow-x-auto",
        // spacing
        "px-4",
        // shape and color
        "border-b border-line bg-white text-[13px]",
      )}
    >
      {children}
      <span role="status" title={hint} className="min-w-24 flex-1 truncate text-right text-xs text-muted">
        {hint}
      </span>
    </div>
  );
}
