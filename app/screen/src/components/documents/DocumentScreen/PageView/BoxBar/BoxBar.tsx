import { clsx } from "clsx";
import type { BoxBarProps } from "./type";

/** The bar between the page's toolbar and its picture: what to improve of the whole page, or the comment on the selected
 * box, and under it what to do now. It keeps one height whatever it holds, so selecting a box never moves the picture
 * under the pointer; controls wider than the bar scroll sideways, never under the hint. */
export function BoxBar({ hint, children }: BoxBarProps) {
  return (
    <div
      className={clsx(
        // layout: the controls' line over the hint's, at one height
        "flex h-22 shrink-0 flex-col justify-center gap-1",
        // spacing
        "px-4",
        // shape and color
        "border-b border-line bg-white text-[13px]",
      )}
    >
      <div className="flex min-w-0 items-center gap-2 overflow-x-auto">{children}</div>
      <span
        role="status"
        title={hint}
        className={clsx(
          // layout
          "min-w-0 truncate",
          // typography and color
          "text-xs text-muted",
        )}
      >
        {hint}
      </span>
    </div>
  );
}
