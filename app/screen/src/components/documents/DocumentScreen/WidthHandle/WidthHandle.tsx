import { clsx } from "clsx";
import type { WidthHandleProps } from "./type";

/** The document's left edge, to drag wider or narrower. Shown only where the document sits beside the page. */
export function WidthHandle({ width, ...handlers }: WidthHandleProps) {
  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label="Width of the document"
      aria-valuenow={width ?? undefined}
      title="Drag to change the width"
      tabIndex={0}
      {...handlers}
      className={clsx(
        // layout: over the document's left edge, from lg only
        "absolute inset-y-0 -left-1 z-10 hidden w-2 lg:block",
        // interaction
        "cursor-col-resize touch-none select-none",
        // color: a line on hover, drag or focus
        "outline-none hover:bg-accent/30 focus-visible:bg-accent/30 active:bg-accent/40",
      )}
    />
  );
}
