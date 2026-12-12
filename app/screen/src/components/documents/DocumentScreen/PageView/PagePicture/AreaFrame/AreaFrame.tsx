import { clsx } from "clsx";
import { areaKind } from "@/lib/documents/areaKind";
import type { AreaFrameProps } from "./type";

/** One area's frame over the picture, drawn in SVG in its kind's color, with a tag above it: its number, its kind,
 * and "?" when a doubt is about it. Clicking either selects the area. */
export function AreaFrame({ frame, onSelect }: AreaFrameProps) {
  const select = () => {
    onSelect(frame.n);
  };
  return (
    <div
      onClick={select}
      className={clsx(
        // place
        "absolute",
        // color
        areaKind(frame.kind),
        // pointer
        "cursor-pointer",
      )}
      style={{ left: `${String(frame.x)}%`, top: `${String(frame.y)}%`, width: `${String(frame.width)}%`, height: `${String(frame.height)}%` }}
    >
      <svg aria-hidden="true" className="absolute inset-0 size-full overflow-visible">
        <rect width="100%" height="100%" className={clsx("stroke-current", frame.selected ? "fill-current/10 stroke-3" : "fill-transparent stroke-2 hover:fill-current/5")} />
      </svg>
      <button
        type="button"
        aria-pressed={frame.selected}
        aria-label={`Area ${String(frame.n)}, ${frame.kind}${frame.label === "" ? "" : `: ${frame.label}`}${frame.doubted ? ", doubted" : ""}`}
        onClick={(event) => {
          event.stopPropagation();
          select();
        }}
        className={clsx(
          // place: just above the frame's top left corner
          "absolute bottom-full -left-px",
          // shape
          "rounded-t-sm px-1.5",
          // color
          "bg-current",
          frame.selected ? "ring-2 ring-current ring-offset-1" : null,
        )}
      >
        <span className="text-[11px]/4 font-semibold whitespace-nowrap text-white">
          {frame.n} {frame.kind}
          {frame.doubted ? " ?" : null}
        </span>
      </button>
    </div>
  );
}
