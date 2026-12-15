import { clsx } from "clsx";
import { areaKind } from "@/lib/documents/areaKind";
import type { AreaFrameProps } from "./type";

/** One area's frame over the picture, drawn in SVG in its kind's color, with a tag above it: its number, its kind,
 * and "?" when a doubt is about it. An area left out of the document is drawn dashed in omit's color, and its tag says
 * so. Clicking either selects the area; a frame under another of the same box is reached by its tag. */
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
        areaKind(frame.omitted ? "omit" : frame.kind),
        // pointer
        "cursor-pointer",
      )}
      style={{ left: `${String(frame.x)}%`, top: `${String(frame.y)}%`, width: `${String(frame.width)}%`, height: `${String(frame.height)}%` }}
    >
      <svg aria-hidden="true" className="absolute inset-0 size-full overflow-visible">
        <rect
          width="100%"
          height="100%"
          strokeDasharray={frame.omitted ? "6 4" : undefined}
          className={clsx("stroke-current", frame.selected ? "fill-current/10 stroke-3" : "fill-transparent stroke-2 hover:fill-current/5")}
        />
      </svg>
      <button
        type="button"
        aria-pressed={frame.selected}
        aria-label={`Area ${String(frame.n)}, ${frame.kind}${frame.label === "" ? "" : `: ${frame.label}`}${frame.omitted ? ", omitted" : ""}${frame.doubted ? ", doubted" : ""}`}
        onClick={(event) => {
          event.stopPropagation();
          select();
        }}
        style={{ left: `calc(${String(frame.stack)} * 5.5rem - 1px)` }}
        className={clsx(
          // place: just above the frame's top left corner, beside the tags of frames before it at that corner
          "absolute bottom-full",
          // shape
          "rounded-t-sm px-1.5",
          // color
          "bg-current",
          frame.selected ? "ring-2 ring-current ring-offset-1" : null,
        )}
      >
        <span className="text-[11px]/4 font-semibold whitespace-nowrap text-white">
          {frame.n} {frame.kind}
          {frame.omitted ? " omitted" : null}
          {frame.doubted ? " ?" : null}
        </span>
      </button>
    </div>
  );
}
