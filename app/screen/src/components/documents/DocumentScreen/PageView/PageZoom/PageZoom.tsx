import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import type { PageZoomProps } from "./type";

/** The buttons that zoom the page's picture, and how far it is zoomed, in percent of the pane's width. */
export function PageZoom({ percent, canZoomIn, canZoomOut, onZoomIn, onZoomOut, onFit }: PageZoomProps) {
  return (
    <div
      role="group"
      aria-label="Zoom"
      title="Pinch, or ctrl or ⌘ with the wheel, to zoom where the pointer is; scroll to move"
      className="ml-auto flex shrink-0 items-center gap-1"
    >
      <Button tone="outline" onClick={onZoomOut} disabled={!canZoomOut} aria-label="Zoom out">
        −
      </Button>
      <span className={clsx("min-w-11 text-center", "text-xs text-muted tabular-nums")}>{percent}%</span>
      <Button tone="outline" onClick={onZoomIn} disabled={!canZoomIn} aria-label="Zoom in">
        +
      </Button>
      <Button tone="outline" onClick={onFit} disabled={!canZoomOut}>
        Fit
      </Button>
    </div>
  );
}
