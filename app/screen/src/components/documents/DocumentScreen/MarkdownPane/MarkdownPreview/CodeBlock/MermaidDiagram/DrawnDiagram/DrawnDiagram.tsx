import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import type { DrawnDiagramProps } from "./type";
import { useDiagramDialog } from "./useDiagramDialog";

/** A drawn diagram, as wide as the pane allows and scrolled sideways past that; clicked, it opens over the whole window,
 * to be zoomed and moved. */
export function DrawnDiagram({ drawn, show }: DrawnDiagramProps) {
  // Taken apart: the React Compiler's lint reads every field of an object one field of which is a ref as a ref.
  const { dialog, viewport, diagram, width, percent, edge, open, close, zoomIn, zoomOut, fit, ownSize, ...on } = useDiagramDialog(drawn);
  return (
    <div className="relative my-2">
      <div className="overflow-x-auto">
        <button
          type="button"
          onClick={open}
          aria-label="Open the diagram larger"
          title="Open the diagram larger"
          className={clsx(
            // layout: as wide as the pane, so the drawing fills it up to its own width
            "block w-full",
            // shape
            "rounded",
            // interaction
            "cursor-zoom-in outline-offset-2 focus-visible:outline-2 focus-visible:outline-accent",
          )}
        >
          <span ref={show} className="block" />
        </button>
      </div>
      <span
        aria-hidden="true"
        className={clsx(
          // layout
          "pointer-events-none absolute top-1 right-1",
          // shape and color
          "rounded border border-line bg-white/90",
          // spacing
          "px-1.5",
          // typography
          "text-[11px] text-muted",
        )}
      >
        Click to enlarge
      </span>
      <dialog
        ref={dialog}
        aria-label="Diagram"
        onKeyDown={on.onKeyDown}
        className={clsx(
          // layout
          "fixed inset-0 m-0 size-full max-h-none max-w-none flex-col open:flex",
          // color
          "bg-white text-ink backdrop:bg-black/40",
        )}
      >
        <div
          className={clsx(
            // layout
            "flex items-center gap-2",
            // spacing
            "px-3 py-2",
            // shape and color
            "border-b border-line",
          )}
        >
          <Button tone="outline" onClick={zoomOut} aria-label="Zoom out">
            −
          </Button>
          <Button tone="outline" onClick={zoomIn} aria-label="Zoom in">
            +
          </Button>
          <Button tone="outline" onClick={fit}>
            Fit
          </Button>
          <Button tone="outline" onClick={ownSize}>
            100%
          </Button>
          <output
            aria-label="Zoom"
            className={clsx(
              // layout
              "min-w-12",
              // typography
              "text-[13px] text-muted tabular-nums",
            )}
          >
            {percent}%
          </output>
          <span
            className={clsx(
              // layout
              "flex-1",
              // typography
              "text-xs text-muted",
            )}
          >
            Drag or scroll to move; pinch, or ctrl or ⌘ with the wheel, to zoom.</span>
          <Button tone="outline" onClick={close}>
            Close
          </Button>
        </div>
        <div
          ref={viewport}
          tabIndex={0}
          aria-label="The diagram, zoomed"
          onPointerDown={on.onPointerDown}
          onPointerMove={on.onPointerMove}
          onPointerUp={on.onPointerUp}
          onPointerCancel={on.onPointerUp}
          onLostPointerCapture={on.onPointerUp}
          className={clsx(
            // layout
            "relative min-h-0 flex-1 overflow-auto",
            // interaction
            "cursor-grab select-none outline-none active:cursor-grabbing",
          )}
        >
          <div className="flex min-h-full w-max min-w-full" style={{ padding: edge }}>
            <div ref={diagram} className="m-auto shrink-0" style={{ width }} />
          </div>
        </div>
      </dialog>
    </div>
  );
}
