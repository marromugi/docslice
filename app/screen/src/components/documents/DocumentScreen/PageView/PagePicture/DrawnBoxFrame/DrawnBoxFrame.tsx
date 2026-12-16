import { clsx } from "clsx";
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

/** A box a person drew, where it is shown now: a thick dashed frame with its letter inside its top left corner, a button
 * that selects it. Its body and tag are what a drag moves; selected, it has a handle on each side and corner to resize
 * it. The marks tell the picture's drags what was taken hold of. */
export function DrawnBoxFrame({ box, selected, canEdit, onSelect }: DrawnBoxFrameProps) {
  const [left, top, width, height] = box.at;
  return (
    <div
      data-box={box.index}
      className={clsx(
        // place
        "absolute",
        // color
        "text-ink",
        // pointer
        "pointer-events-auto",
      )}
      style={{ left: `${String(left * 100)}%`, top: `${String(top * 100)}%`, width: `${String(width * 100)}%`, height: `${String(height * 100)}%` }}
    >
      <svg aria-hidden="true" className="absolute inset-0 size-full overflow-visible">
        <rect
          width="100%"
          height="100%"
          strokeDasharray="8 5"
          className={clsx("stroke-current stroke-4", selected ? "fill-current/20" : "fill-current/5")}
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
        title={box.said === "" ? undefined : box.said}
        aria-label={`Box ${box.letter}${box.said === "" ? "" : `: ${box.said}`}`}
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
        <span className="text-[11px]/4 font-semibold whitespace-nowrap text-white">{box.letter}</span>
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
    </div>
  );
}
