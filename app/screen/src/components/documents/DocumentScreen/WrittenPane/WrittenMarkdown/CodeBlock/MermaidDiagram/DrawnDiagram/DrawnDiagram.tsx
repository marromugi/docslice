import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import type { DrawnDiagramProps } from "./type";
import { useDiagramDialog } from "./useDiagramDialog";

/** A drawn diagram, as wide as the pane allows and scrolled sideways past that, and a button that opens it over
 * the whole window, to be zoomed and moved. */
export function DrawnDiagram({ drawn, show }: DrawnDiagramProps) {
  // Taken apart: the React Compiler's lint reads every field of an object one field of which is a ref as a ref.
  const { dialog, viewport, diagram, width, percent, edge, open, close, zoomIn, zoomOut, fit, ownSize, ...on } = useDiagramDialog(drawn);
  return (
    <div className="group/diagram relative">
      <div ref={show} className="overflow-x-auto" />
      <Button
        data-added
        tone="outline"
        onClick={open}
        aria-label="Open the diagram larger"
        className={clsx(
          // layout
          "absolute right-1 bottom-1",
          // in sight only while the diagram is pointed at, or it is reached by key
          "opacity-0 group-hover/diagram:opacity-100 focus-visible:opacity-100",
        )}
      >
        Enlarge
      </Button>
      <dialog
        ref={dialog}
        aria-label="Diagram"
        data-added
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
