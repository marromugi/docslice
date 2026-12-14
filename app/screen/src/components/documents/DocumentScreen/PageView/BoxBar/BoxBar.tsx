import { clsx } from "clsx";
import type { BoxBarProps } from "./type";

/** The bar between the page's toolbar and its picture: the selected box's controls, if any, and what can be done on
 * the picture now. It keeps one height whatever it holds, so selecting a box never moves the picture under the
 * pointer. */
export function BoxBar({ hint, children }: BoxBarProps) {
  return (
    <div
      className={clsx(
        // layout: one line, whose controls shrink to fit it
        "flex h-11 shrink-0 items-center gap-2 overflow-hidden",
        // spacing
        "px-4",
        // shape and color
        "border-b border-line bg-white text-[13px]",
      )}
    >
      {children}
      <span
        role="status"
        title={hint}
        className={clsx(
          // layout: it gives way to the box's controls
          "min-w-0 flex-1 truncate text-right",
          // typography and color
          "text-xs text-muted",
        )}
      >
        {hint}
      </span>
    </div>
  );
}
