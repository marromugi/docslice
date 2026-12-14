import { clsx } from "clsx";
import { areaKind } from "@/lib/documents/areaKind";
import { type Handle, handles } from "@/lib/documents/reshape";
import type { DrawnBoxFrameProps } from "./type";

/** Where each handle sits on the frame, and the pointer over it. */
const handleClasses: Record<Handle, string> = {
  n: "top-0 left-1/2 cursor-ns-resize",
  ne: "top-0 left-full cursor-nesw-resize",
  e: "top-1/2 left-full cursor-ew-resize",
  se: "top-full left-full cursor-nwse-resize",
  s: "top-full left-1/2 cursor-ns-resize",
  sw: "top-full left-0 cursor-nesw-resize",
  w: "top-1/2 left-0 cursor-ew-resize",
  nw: "top-0 left-0 cursor-nwse-resize",
};

/** A box a person drew, where it is shown now: a thick frame in its kind's color (dashed for ?, shaded for omit) with
 * its letter and kind inside its top left corner, a button that selects it. Its body and tag are what a drag moves;
 * selected, it has a handle on each side and corner to resize it and a knob on its right to drag a link out of. The
 * marks tell the picture's drags what was taken hold of. */
export function DrawnBoxFrame({ box, selected, canEdit, onSelect }: DrawnBoxFrameProps) {
  const [left, top, width, height] = box.at;
  const { kind, said } = box;
  return (
    <div
      data-box={box.index}
      className={clsx(
        // place
        "absolute",
        // color
        areaKind(kind),
        // pointer
        "pointer-events-auto",
      )}
      style={{ left: `${String(left * 100)}%`, top: `${String(top * 100)}%`, width: `${String(width * 100)}%`, height: `${String(height * 100)}%` }}
    >
      <svg aria-hidden="true" className="absolute inset-0 size-full overflow-visible">
        <rect
          width="100%"
          height="100%"
          strokeDasharray={kind === "?" ? "8 5" : undefined}
          className={clsx("stroke-current stroke-4", kind === "omit" || selected ? "fill-current/20" : "fill-current/5")}
        />
      </svg>
      <div
        data-grip="move"
        aria-hidden="true"
        className={clsx(
          // place
          "absolute inset-0",
          // pointer
          canEdit ? "cursor-move" : "cursor-pointer",
        )}
      />
      <button
        type="button"
        data-grip="move"
        aria-pressed={selected}
        aria-label={`Box ${box.letter}, ${kind}${said === "" ? "" : `: ${said}`}`}
        onClick={() => {
          onSelect(box.index);
        }}
        className={clsx(
          // place: inside the frame's top left corner
          "absolute top-0 left-0",
          // shape
          "px-1.5",
          // color
          "bg-current",
          selected ? "ring-2 ring-current ring-offset-1" : null,
          // pointer
          canEdit ? "cursor-move" : "cursor-pointer",
        )}
      >
        <span className="text-[11px]/4 font-semibold whitespace-nowrap text-white">
          {box.letter} {kind}
        </span>
      </button>
      {selected && canEdit
        ? handles.map((handle) => (
            <span
              key={handle}
              data-grip={handle}
              aria-hidden="true"
              className={clsx(
                // place: centred on the side or corner it moves
                "absolute size-2.5 -translate-1/2",
                handleClasses[handle],
                // shape and color
                "border-2 border-current bg-white",
              )}
            />
          ))
        : null}
      {selected && canEdit ? (
        <span
          data-grip="link"
          title={`Drag to a box or area to link box ${box.letter} to it`}
          aria-hidden="true"
          className={clsx(
            // place: out from the right side's handle
            "absolute top-1/2 left-[calc(100%+14px)] -translate-y-1/2",
            // shape and color
            "size-3.5 rounded-full border-2 border-white bg-current shadow",
            // pointer
            "cursor-crosshair",
          )}
        />
      ) : null}
    </div>
  );
}
